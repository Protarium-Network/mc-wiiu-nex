package nex

import (
	"fmt"
	"os"
	"strconv"

	nexgo "github.com/PretendoNetwork/nex-go/v2"
	common_globals "github.com/PretendoNetwork/nex-protocols-common-go/v2/globals"
	common_matchmaking "github.com/PretendoNetwork/nex-protocols-common-go/v2/match-making"
	common_matchmakingext "github.com/PretendoNetwork/nex-protocols-common-go/v2/match-making-ext"
	common_matchmakeextension "github.com/PretendoNetwork/nex-protocols-common-go/v2/matchmake-extension"
	common_nat_traversal "github.com/PretendoNetwork/nex-protocols-common-go/v2/nat-traversal"
	common_secure "github.com/PretendoNetwork/nex-protocols-common-go/v2/secure-connection"
	matchmaking "github.com/PretendoNetwork/nex-protocols-go/v2/match-making"
	matchmakingext "github.com/PretendoNetwork/nex-protocols-go/v2/match-making-ext"
	matchmakeextension "github.com/PretendoNetwork/nex-protocols-go/v2/matchmake-extension"
	nat_traversal "github.com/PretendoNetwork/nex-protocols-go/v2/nat-traversal"
	secure "github.com/PretendoNetwork/nex-protocols-go/v2/secure-connection"

	"github.com/Protarium-Network/mc-wiiu/globals"
)

var SecureServer *nexgo.PRUDPServer
var SecureEndpoint *nexgo.PRUDPEndPoint

func StartSecureServer() {
	SecureServer = nexgo.NewPRUDPServer()

	// Wrong value = 106-0502 / endless CONNECT retransmit.
	// LegacyConnectionSignature=True only if the NEX version is lower than 3.2.0.
	// Minecraft Wii U is NEX 3.10.0, so it must be false.
	SecureServer.PRUDPV1Settings.LegacyConnectionSignature = globals.LegacyConnectionSignature

	SecureServer.LibraryVersions.SetDefault(nexgo.NewLibraryVersion(globals.NEXMajor, globals.NEXMinor, globals.NEXPatch))
	SecureServer.AccessKey = globals.AccessKey

	SecureEndpoint = nexgo.NewPRUDPEndPoint(1)
	SecureEndpoint.IsSecureEndPoint = true
	SecureEndpoint.ServerAccount = globals.SecureServerAccount
	SecureEndpoint.AccountDetailsByPID = globals.AccountDetailsByPID
	SecureEndpoint.AccountDetailsByUsername = globals.AccountDetailsByUsername

	// Structure headers are used by NEX 3.5.0 and newer (Minecraft is 3.10.0).
	SecureServer.ByteStreamSettings.UseStructureHeader = true

	SecureServer.BindPRUDPEndPoint(SecureEndpoint)
	globals.SecureEndpoint = SecureEndpoint
	globals.MatchmakingManager = common_globals.NewMatchmakingManager(SecureEndpoint, globals.Postgres)

	SecureEndpoint.OnData(func(packet nexgo.PacketInterface) {
		request := packet.RMCMessage()
		if request == nil {
			return
		}
		pid := uint64(packet.Sender().PID())
		fmt.Printf("[MCU] PID=%d protocol=%s (0x%02X) method=0x%02X\n", pid, globals.GetProtocolNameByID(request.ProtocolID), request.ProtocolID, request.MethodID)
	})

	SecureEndpoint.OnConnectionEnded(func(connection *nexgo.PRUDPConnection) {
		fmt.Printf("[MCU Secure] PID=%d disconnected\n", uint64(connection.PID()))
	})

	SecureEndpoint.OnError(func(err *nexgo.Error) {
		globals.Logger.Errorf("[MCU Secure] %v", err)
	})

	secureProtocol := secure.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(secureProtocol)
	secureCommon := common_secure.NewCommonProtocol(secureProtocol)
	secureCommon.EnableInsecureRegister()
	secureCommon.CreateReportDBRecord = CreateReportDBRecord

	natTraversalProtocol := nat_traversal.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(natTraversalProtocol)
	common_nat_traversal.NewCommonProtocol(natTraversalProtocol)

	matchMakingProtocol := matchmaking.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(matchMakingProtocol)
	commonMatchMakingProtocol := common_matchmaking.NewCommonProtocol(matchMakingProtocol)
	commonMatchMakingProtocol.SetManager(globals.MatchmakingManager)

	matchMakingExtProtocol := matchmakingext.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(matchMakingExtProtocol)
	commonMatchMakingExtProtocol := common_matchmakingext.NewCommonProtocol(matchMakingExtProtocol)
	commonMatchMakingExtProtocol.SetManager(globals.MatchmakingManager)

	matchmakeExtensionProtocol := matchmakeextension.NewProtocol()
	globals.SecureEndpoint.RegisterServiceProtocol(matchmakeExtensionProtocol)
	commonMatchmakeExtensionProtocol := common_matchmakeextension.NewCommonProtocol(matchmakeExtensionProtocol)
	commonMatchmakeExtensionProtocol.SetManager(globals.MatchmakingManager)
	commonMatchmakeExtensionProtocol.CleanupSearchMatchmakeSession = cleanupSearchMatchmakeSession
	registerMatchmakingDebugHooks(commonMatchmakeExtensionProtocol)

	globals.MatchmakingManager.GetUserFriendPIDs = globals.GetUserFriendPIDs

	port, err := strconv.Atoi(os.Getenv("PN_MCU_SECURE_PORT"))
	if err != nil || port < 1 || port > 65535 {
		port = 60000
	}

	globals.Logger.Successf("[MCU] Secure server listening on UDP %d", port)
	SecureServer.Listen(port)
}
