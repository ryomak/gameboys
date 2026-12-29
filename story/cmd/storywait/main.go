// storywait は、偽物の AI で動かした storyd を相手に1プレイ遊び、選択を送ってから続きが届くまでの時間を測る。
//
// story/ で実行する。後ろに並べた引数は storyd に渡す。
//
//	go run ./cmd/storywait -delay 5s -read 10s -choices 3 -- -prefetch=false
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ryomak/gameboys/story/builtin"
	"github.com/ryomak/gameboys/story/engine"
	"github.com/ryomak/gameboys/story/message"
	"github.com/ryomak/gameboys/story/protocol"
)

// settle は、結末が届いた後に、取り消された生成の記録が出そろうのを待つ時間。
const settle = 300 * time.Millisecond

func main() {
	delay := flag.Duration("delay", 5*time.Second, "偽物の AI が1回の生成にかける時間")
	read := flag.Duration("read", 10*time.Second, "場面が届いてから選択を送るまでの時間")
	choices := flag.Int("choices", engine.SceneCount, "選択する回数。最後まで遊ばないときは、呼び出し数を出さない")
	flag.Parse()
	if *choices < 1 || *choices > engine.SceneCount {
		log.Fatalf("-choices は 1 から %d にしてください: %d", engine.SceneCount, *choices)
	}

	log.SetFlags(0)
	if err := run(*delay, *read, *choices, flag.Args()); err != nil {
		log.Fatal(err)
	}
}

func run(delay, read time.Duration, choices int, flags []string) error {
	s, err := startStoryd(append([]string{"-mode", "fake", "-port", "0", "-fake-delay", delay.String()}, flags...))
	if err != nil {
		return err
	}
	defer s.stop()

	waits, err := play(s.addr, read, choices)
	if err != nil {
		return err
	}
	time.Sleep(settle)
	s.stop()

	slices.Sort(waits)
	fmt.Printf("生成=%v 読む時間=%v 選択=%d回\n", delay, read, len(waits))
	fmt.Printf("選択後の待ち時間 最短=%v 中央=%v 最長=%v\n", waits[0], waits[len(waits)/2], waits[len(waits)-1])
	if len(waits) == engine.SceneCount {
		fmt.Println(s.usage())
	}
	fmt.Printf("metric: %.1f ms\n", float64(waits[len(waits)/2].Microseconds())/1000)
	return nil
}

// play は choices 回の選択まで遊び、選択を送ってから次の場面か結末が届くまでの時間を返す。
func play(addr string, read time.Duration, choices int) ([]time.Duration, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	state := engine.New(builtin.Stages()[0])
	r := message.Request{Play: 1, Number: 1, Stage: state.Stage(), Scene: 1, Health: state.Health(), Trust: state.Trust()}
	body, _, err := ask(conn, r)
	if err != nil {
		return nil, err
	}
	var waits []time.Duration
	for len(waits) < choices {
		scene, ok := body.(message.Scene)
		if !ok {
			return nil, fmt.Errorf("場面%dが届きません: %+v", r.Scene, body)
		}
		time.Sleep(read)
		pick := r.Scene % len(scene.Choices)
		if state, err = state.Choose(scene.Scene, pick); err != nil {
			return nil, err
		}
		kind, _ := state.Ending()
		r = message.Request{
			Play: r.Play, Number: r.Number + 1, Stage: r.Stage, Scene: r.Scene + 1,
			Health: state.Health(), Trust: state.Trust(), Items: state.Items(),
			Events: append(r.Events, scene.Summary), Last: scene.Choices[pick], Ending: kind,
		}
		var wait time.Duration
		if body, wait, err = ask(conn, r); err != nil {
			return nil, err
		}
		waits = append(waits, wait)
	}
	if _, ok := body.(message.Ending); state.Finished() && !ok {
		return nil, fmt.Errorf("結末が届きません: %+v", body)
	}
	return waits, nil
}

func ask(conn net.Conn, r message.Request) (message.Body, time.Duration, error) {
	frame, err := message.EncodeRequest(r)
	if err != nil {
		return nil, 0, err
	}
	start := time.Now()
	if _, err := conn.Write(frame); err != nil {
		return nil, 0, err
	}
	var decoder protocol.Decoder
	buf := make([]byte, protocol.MaxFrame)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return nil, 0, err
		}
		decoder.Write(buf[:n])
		m, err := decoder.Next()
		if errors.Is(err, protocol.ErrTruncated) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		reply, err := message.DecodeReply(m)
		if err != nil {
			return nil, 0, err
		}
		if reply.Play != r.Play || reply.Number != r.Number {
			return nil, 0, fmt.Errorf("別の依頼への応答です: %d/%d", reply.Play, reply.Number)
		}
		return reply.Body, time.Since(start), nil
	}
}

type storyd struct {
	addr string
	stop func()
	logs *strings.Builder // stop の後に読む
}

func startStoryd(args []string) (*storyd, error) {
	dir, err := os.MkdirTemp("", "storywait")
	if err != nil {
		return nil, err
	}
	bin := filepath.Join(dir, "storyd")
	if out, err := exec.Command("go", "build", "-o", bin, "./cmd/storyd").CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("storyd をビルドできません: %w\n%s", err, out)
	}
	cmd := exec.Command(bin, args...)
	stderr, err := cmd.StderrPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}

	s := &storyd{logs: &strings.Builder{}}
	lines := bufio.NewReader(stderr)
	copied := make(chan struct{})
	stopped := false
	s.stop = func() {
		if stopped {
			return
		}
		stopped = true
		cmd.Process.Kill()
		<-copied
		cmd.Wait()
		os.RemoveAll(dir)
	}
	for s.addr == "" {
		line, err := lines.ReadString('\n')
		s.logs.WriteString(line)
		if err != nil {
			close(copied)
			s.stop()
			return nil, fmt.Errorf("storyd が待ち受けを始めません: %w\n%s", err, s.logs)
		}
		if _, rest, ok := strings.Cut(line, "待ち受け中: "); ok {
			s.addr = strings.Fields(rest)[0]
		}
	}
	go func() {
		defer close(copied)
		io.Copy(s.logs, lines)
	}()
	return s, nil
}

var generation = regexp.MustCompile(`生成 プレイ=.* 入力トークン=(\d+) 出力トークン=(\d+) `)

// usage は、記録に出た生成を数え、トークン数を合計する。
func (s *storyd) usage() string {
	calls := generation.FindAllStringSubmatch(s.logs.String(), -1)
	var input, output int
	for _, c := range calls {
		in, _ := strconv.Atoi(c[1])
		out, _ := strconv.Atoi(c[2])
		input, output = input+in, output+out
	}
	return fmt.Sprintf("AI の呼び出し=%d回 入力トークン=%d 出力トークン=%d", len(calls), input, output)
}
