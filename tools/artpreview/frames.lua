-- monster の描き直しにかかるフレーム数を、mGBA 0.11 以上の --script で測る。
-- 使い方は monster/docs/art-baseline.md にある。環境変数 OUT のディレクトリに frames.txt と画面を書き出す。

local out = assert(os.getenv("OUT"), "OUT is not set")
local log = assert(io.open(out .. "/frames.txt", "w"))
local KEY = { A = 0, RIGHT = 4, LEFT = 5, UP = 6, DOWN = 7 }
-- 画面の上端がこの色番号なら戦闘とみなす。game/art.go の colorSky。
-- マップの絵に使うか、戦闘の背景を変えたら、in_battle も直す
local SKY = 1
local WALK_LIMIT = 1000 -- これだけ待っても歩き終えなければ、測定を失敗にする

local frame, flips, page = 0, {}, nil

local function say(...)
  log:write(string.format(...), "\n")
  log:flush()
end

local function wait(frames)
  for _ = 1, frames do coroutine.yield() end
end

local function shot(name)
  emu:screenshot(out .. "/" .. name .. ".png")
end

local function in_battle()
  local base = emu:read16(0x04000000) & 0x10 ~= 0 and 0x0600A000 or 0x06000000
  return emu:read8(base + 140) == SKY
end

-- 表示面が切り替わった間隔を、切り替わった順に書く
local function report(name, pressed)
  local gaps = {}
  for i = 2, #flips do gaps[#gaps + 1] = flips[i] - flips[i - 1] end
  say("%s: redraws=%d first=%s gaps=%s", name, #flips,
    flips[1] and flips[1] - pressed or "none", table.concat(gaps, ","))
end

local function press(name, key)
  flips = {}
  local pressed = frame
  emu:addKey(key)
  wait(8)
  emu:clearKey(key)
  wait(110)
  report(name, pressed)
end

-- cells マスを続けて歩く。戦闘が始まったら true を返す。
-- 次のマスへ歩き始めないよう、着く2回前の描き直しでキーを離す。残りは離しても最後まで歩く。
-- 4 は1マスの描き直しの回数（game/walk.go の TileSize / walkSpeed）。歩く速さを変えたら直す
local function walk(name, key, cells)
  flips = {}
  local pressed = frame
  emu:addKey(key)
  while #flips < cells * 4 - 2 and not in_battle() do
    assert(frame - pressed < WALK_LIMIT, name .. ": walk did not finish")
    wait(1)
  end
  emu:clearKey(key)
  wait(40)
  report(name, pressed)
  return in_battle()
end

local function play()
  wait(400) -- タイトルが出るまで待つ。早く押すと取りこぼす
  shot("title")
  press("partner", KEY.A)
  shot("partner")
  press("confirm", KEY.A)
  press("town", KEY.A)
  shot("town")

  walk("town up", KEY.UP, 1)
  walk("town down", KEY.DOWN, 1)
  -- 南の端に並ぶ木のすぐ奥を歩く。手前の葉が主人公に重なるので、描き直しが重い
  walk("town to the trees", KEY.DOWN, 5)
  walk("town behind trees left", KEY.LEFT, 8)
  walk("town behind trees right", KEY.RIGHT, 17)
  shot("town-trees")
  walk("town behind trees back", KEY.LEFT, 9)
  walk("town from the trees", KEY.UP, 5)
  walk("town left", KEY.LEFT, 3)
  walk("town right", KEY.RIGHT, 12)
  walk("town exit", KEY.RIGHT, 1)
  walk("grassland right", KEY.RIGHT, 14)
  -- (21, 5) は、画面に映る木が最も多いマス
  walk("grassland to most trees", KEY.RIGHT, 6)
  walk("grassland most trees up", KEY.UP, 5)
  shot("grassland-trees")
  walk("grassland most trees left", KEY.LEFT, 5)
  walk("grassland most trees right", KEY.RIGHT, 5)
  walk("grassland most trees down", KEY.DOWN, 5)
  walk("grassland from most trees", KEY.LEFT, 6)
  walk("grassland left", KEY.LEFT, 9)
  shot("grassland")
  walk("grassland up", KEY.UP, 7)
  local key = KEY.RIGHT
  while not in_battle() and not walk("tall grass", key, 7) do
    key = key == KEY.RIGHT and KEY.LEFT or KEY.RIGHT
  end

  wait(60)
  shot("battle-message")
  press("battle command", KEY.A)
  shot("battle-command")
  press("battle cursor", KEY.DOWN)
  press("battle cursor", KEY.UP)
  press("battle moves", KEY.A)
  shot("battle-moves")
  press("battle move cursor", KEY.DOWN)
  press("battle move cursor", KEY.UP)
  press("battle attack (HP bar)", KEY.A)
  shot("battle-attack")
  say("done")
end

local script = coroutine.create(play)
callbacks:add("frame", function()
  frame = frame + 1
  local shown = emu:read16(0x04000000) & 0x10
  if page ~= nil and shown ~= page then flips[#flips + 1] = frame end
  page = shown
  if coroutine.status(script) == "dead" then return end
  local ok, err = coroutine.resume(script)
  if not ok then say("error: %s", err) end
end)
