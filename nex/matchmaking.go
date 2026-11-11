package nex

import (
	"github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/types"
	common_matchmakeextension "github.com/PretendoNetwork/nex-protocols-common-go/v2/matchmake-extension"
	matchmakingtypes "github.com/PretendoNetwork/nex-protocols-go/v2/match-making/types"

	"github.com/Protarium-Network/mc-wiiu/globals"
)

// cleanupSearchMatchmakeSession prepares the session a client sends to
// AutoMatchmakePostpone before it is used as a search template.
//
// The common library copies the client's session and looks for a stored
// session that matches it. Two fields are specific to the searching player
// rather than to the game being looked for, so they are reset on the copy:
//
//   - MatchmakeParam: per-request matchmaking parameters.
//   - ApplicationBuffer: game-specific blob (host-side options, name, ...).
//
// Only the search copy is modified; the session that gets registered when no
// match is found is untouched. A nil session is ignored.
func cleanupSearchMatchmakeSession(session *matchmakingtypes.MatchmakeSession) {
	if session == nil {
		return
	}

	globals.Debugf("search session before cleanup: appBuffer=%d bytes", len(session.ApplicationBuffer))

	session.MatchmakeParam = matchmakingtypes.NewMatchmakeParam()
	session.ApplicationBuffer = types.NewBuffer(nil)
}

// senderPID returns the PID of the player who sent the packet, or 0 if unknown.
func senderPID(packet nex.PacketInterface) uint64 {
	if packet == nil || packet.Sender() == nil {
		return 0
	}

	return uint64(packet.Sender().PID())
}

// registerMatchmakingDebugHooks logs matchmaking activity when PN_MCU_DEBUG=1.
// Only identifiers are logged, never the full sessions.
func registerMatchmakingDebugHooks(protocol *common_matchmakeextension.CommonProtocol) {
	protocol.OnAfterCreateMatchmakeSession = func(packet nex.PacketInterface, _ matchmakingtypes.GatheringHolder, _ types.String, participationCount types.UInt16) {
		globals.Debugf("PID=%d created a session (participants=%d)", senderPID(packet), uint16(participationCount))
	}

	protocol.OnAfterAutoMatchmakePostpone = func(packet nex.PacketInterface, _ matchmakingtypes.GatheringHolder, _ types.String) {
		globals.Debugf("PID=%d used auto-matchmake", senderPID(packet))
	}

	protocol.OnAfterJoinMatchmakeSession = func(packet nex.PacketInterface, gid types.UInt32, _ types.String) {
		globals.Debugf("PID=%d joined session %d", senderPID(packet), uint32(gid))
	}

	protocol.OnAfterOpenParticipation = func(packet nex.PacketInterface, gid types.UInt32) {
		globals.Debugf("PID=%d opened participation of session %d", senderPID(packet), uint32(gid))
	}

	protocol.OnAfterCloseParticipation = func(packet nex.PacketInterface, gid types.UInt32) {
		globals.Debugf("PID=%d closed participation of session %d", senderPID(packet), uint32(gid))
	}

	protocol.OnAfterBrowseMatchmakeSession = func(packet nex.PacketInterface, _ matchmakingtypes.MatchmakeSessionSearchCriteria, _ types.ResultRange) {
		globals.Debugf("PID=%d browsed sessions", senderPID(packet))
	}
}
