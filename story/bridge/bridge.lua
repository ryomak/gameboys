-- story の ROM と storyd の間で、バイト列をそのまま受け渡す。
-- 領域の並びは story/mailbox/mailbox.go と合わせる。

local HOST = "127.0.0.1"
-- storyd の -port（story/cmd/storyd/config.go）と合わせる。
local PORT = 8765
local RETRY_FRAMES = 60

local IWRAM_START = 0x03000000
local IWRAM_SIZE = 0x8000
local MAGIC = "GBSTORY-MAILBOX1"
local SELF = 16
local CAPACITY = 20
local OUT_LEN = 24
local IN_LEN = 28
local LINK = 32
local DATA = 36

local base = nil
local conn = nil
local unsent = ""
local retryAt = 0
local frames = 0

local function isMailbox(address)
	return emu:readRange(address, #MAGIC) == MAGIC and emu:read32(address + SELF) == address
end

local function findMailbox()
	local iwram = emu:readRange(IWRAM_START, IWRAM_SIZE)
	local at = iwram:find(MAGIC, 1, true)
	while at do
		local address = IWRAM_START + at - 1
		if isMailbox(address) then
			console:log(string.format("bridge: 受け渡し領域 0x%08X", address))
			return address
		end
		at = iwram:find(MAGIC, at + 1, true)
	end
	return nil
end

local function disconnect(reason)
	console:log("bridge: 切断: " .. tostring(reason))
	conn:close()
	conn = nil
	unsent = ""
end

local function connect()
	local sock = socket.tcp()
	if sock:connect(HOST, PORT) then
		conn = sock
		console:log("bridge: 接続しました")
	else
		sock:close()
	end
end

local function sendFromGame()
	if unsent == "" then
		local length = emu:read32(base + OUT_LEN)
		if length == 0 then
			return
		end
		unsent = emu:readRange(base + DATA, length)
		emu:write32(base + OUT_LEN, 0)
	end
	local sent, err = conn:send(unsent)
	if sent then
		unsent = unsent:sub(sent + 1)
	elseif err ~= socket.ERRORS.AGAIN then
		disconnect(err)
	end
end

local function receiveToGame()
	if emu:read32(base + IN_LEN) ~= 0 then
		return
	end
	local ready, pollErr = conn:hasdata()
	if pollErr then
		disconnect(pollErr)
		return
	end
	if not ready then
		return
	end
	local capacity = emu:read32(base + CAPACITY)
	local data, err = conn:receive(capacity)
	if not data then
		disconnect(err)
		return
	end
	local start = base + DATA + capacity
	for i = 1, #data do
		emu:write8(start + i - 1, data:byte(i))
	end
	emu:write32(base + IN_LEN, #data)
end

callbacks:add("frame", function()
	frames = frames + 1
	local retry = frames >= retryAt
	if retry then
		retryAt = frames + RETRY_FRAMES
	end

	if base and not isMailbox(base) then
		base = nil
	end
	if not base and retry then
		base = findMailbox()
	end
	if not conn and retry then
		connect()
	end

	if base and conn then
		receiveToGame()
	end
	if base and conn then
		sendFromGame()
	end
	if base and conn then
		emu:write32(base + LINK, 1)
	end
end)
