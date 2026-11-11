package globals

const (
	GameServerID = "101D9D00"
	AccessKey    = "f1b61c8e"

	NEXMajor = 3
	NEXMinor = 10
	NEXPatch = 0
)

// Wrong value = 106-0502 / endless CONNECT retransmit.
// LegacyConnectionSignature=True only if the NEX version is lower than 3.2.0.
// Minecraft Wii U is NEX 3.10.0, so it must be false.
var LegacyConnectionSignature = false
