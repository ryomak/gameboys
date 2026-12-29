package message

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ryomak/gameboys/common/font"
	"github.com/ryomak/gameboys/story/engine"
)

// 文章の上限（文字数）。最大の依頼と応答が protocol.MaxPayload に収まるように決めている。
const (
	MaxText             = 400 // 場面の本文と、結末の文章
	MaxChoice           = 16  // 全角で画面の1行に収まる
	MaxSummary          = 50
	MaxItem             = 10
	MaxEndingName       = 12 // 全角で見出しに収まる
	MaxStageName        = 10
	MaxStageDescription = 40
)

// ChoiceCount は、場面の応答に要る選択肢の数。
const ChoiceCount = 3

// 拒んだ理由。返すエラーには、場所と実際の値も付く。
var (
	ErrMalformed   = errors.New("message: 依頼か応答の形式ではない")
	ErrEmpty       = errors.New("文章が空")
	ErrTooLong     = errors.New("文字数が上限を超えている")
	ErrCharacter   = errors.New("使えない文字がある")
	ErrChoiceCount = errors.New("選択肢の数が違う")
	ErrSameChoices = errors.New("選択肢がすべて同じ")
	ErrRange       = errors.New("値が範囲外")
)

// invalid は、検証で拒んだ場所と理由。
type invalid struct {
	field  string
	reason error
	detail string
}

func (e *invalid) Error() string {
	s := "message: " + e.field + ": " + e.reason.Error()
	if e.detail != "" {
		s += "（" + e.detail + "）"
	}
	return s
}

func (e *invalid) Unwrap() error { return e.reason }

// Validate は、上限や範囲から外れた値があれば、その場所と理由を返す。
func (r Request) Validate() error {
	if err := firstError(
		checkText("舞台の名前", r.Stage.Name, MaxStageName, false),
		checkText("舞台の説明", r.Stage.Description, MaxStageDescription, false),
		checkRange("場面番号", r.Scene, 1, EndingScene),
		checkRange("体力", int(r.Health), engine.StatMin, engine.StatMax),
		checkRange("信頼", int(r.Trust), engine.StatMin, engine.StatMax),
		checkRange("持ち物の数", len(r.Items), 0, engine.MaxItems),
		checkRange("出来事の数", len(r.Events), r.Scene-1, r.Scene-1),
	); err != nil {
		return err
	}
	for i, item := range r.Items {
		if err := checkText("持ち物"+strconv.Itoa(i+1), item, MaxItem, false); err != nil {
			return err
		}
	}
	for i, event := range r.Events {
		if err := checkText("出来事"+strconv.Itoa(i+1), event, MaxSummary, false); err != nil {
			return err
		}
	}
	if err := r.checkEnding(); err != nil {
		return err
	}
	if r.Scene > 1 {
		return checkChoice("直前の選択", r.Last)
	}
	if r.Last != (engine.Choice{}) {
		return &invalid{"直前の選択", ErrRange, "最初の場面にはない"}
	}
	return nil
}

func (r Request) checkEnding() error {
	if r.Scene != EndingScene {
		if r.Ending != "" {
			return &invalid{"結末の種類", ErrRange, "場面の依頼にはない"}
		}
		return nil
	}
	if !slices.Contains(engine.Endings(), r.Ending) {
		return &invalid{"結末の種類", ErrRange, strconv.Quote(string(r.Ending)) + "は一覧にない"}
	}
	return nil
}

func (s Scene) Validate() error {
	if len(s.Choices) != ChoiceCount {
		return &invalid{"選択肢", ErrChoiceCount, strconv.Itoa(len(s.Choices)) + "個、必要なのは" + strconv.Itoa(ChoiceCount) + "個"}
	}
	if err := checkText("本文", s.Text, MaxText, true); err != nil {
		return err
	}
	sameText, sameEffect := true, true
	for i, c := range s.Choices {
		if err := checkChoice("選択肢"+strconv.Itoa(i+1), c); err != nil {
			return err
		}
		sameText = sameText && c.Text == s.Choices[0].Text
		sameEffect = sameEffect && c.Effect == s.Choices[0].Effect
	}
	if sameText {
		return &invalid{"選択肢の文章", ErrSameChoices, ""}
	}
	if sameEffect {
		return &invalid{"選択肢の状態変化", ErrSameChoices, ""}
	}
	if !s.Background.Valid() {
		return &invalid{"背景番号", ErrRange, strconv.Itoa(int(s.Background)) + "は一覧にない"}
	}
	return checkText("要約", s.Summary, MaxSummary, false)
}

func (e Ending) Validate() error {
	return firstError(
		checkText("結末の名前", e.Name, MaxEndingName, false),
		checkText("結末の文章", e.Text, MaxText, true),
	)
}

func (f Failure) Validate() error {
	return checkRange("失敗の理由", int(f), int(FailureTimeout), int(FailureInvalid))
}

func checkChoice(field string, c engine.Choice) error {
	if err := firstError(
		checkText(field+"の文章", c.Text, MaxChoice, false),
		checkRange(field+"の体力の変化", int(c.Effect.Health), -engine.MaxChange, engine.MaxChange),
		checkRange(field+"の信頼の変化", int(c.Effect.Trust), -engine.MaxChange, engine.MaxChange),
	); err != nil {
		return err
	}
	if c.Effect.Gain != "" {
		if err := checkText(field+"で得る物", c.Effect.Gain, MaxItem, false); err != nil {
			return err
		}
	}
	if c.Effect.Lose != "" {
		return checkText(field+"で失う物", c.Effect.Lose, MaxItem, false)
	}
	return nil
}

// checkText は、文章が空でなく、limit 文字以内で、フォントにある文字だけかを確かめる。lines なら改行も許す。
// 不正な UTF-8 は、フォントにない U+FFFD として読まれるので、ここで拒まれる。
func checkText(field, s string, limit int, lines bool) error {
	if strings.Trim(s, " 　\n") == "" {
		return &invalid{field, ErrEmpty, ""}
	}
	if n := utf8.RuneCountInString(s); n > limit {
		return &invalid{field, ErrTooLong, strconv.Itoa(n) + "文字、上限は" + strconv.Itoa(limit) + "文字"}
	}
	for _, r := range s {
		if !font.Has(r) && !(lines && r == '\n') {
			return &invalid{field, ErrCharacter, "U+" + strings.ToUpper(strconv.FormatInt(int64(r), 16))}
		}
	}
	return nil
}

func checkRange(field string, value, low, high int) error {
	if value < low || value > high {
		return &invalid{field, ErrRange, strconv.Itoa(value) + "、範囲は" + strconv.Itoa(low) + "から" + strconv.Itoa(high)}
	}
	return nil
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
