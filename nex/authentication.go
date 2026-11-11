package nex

import (
	"fmt"
	"os"
	"strconv"

	nexgo "github.com/PretendoNetwork/nex-go/v2"
	"github.com/PretendoNetwork/nex-go/v2/constants"
	"github.com/PretendoNetwork/nex-go/v2/types"
	common_ticket_granting "github.com/PretendoNetwork/nex-protocols-common-go/v2/ticket-granting"
	ticket_granting "github.com/PretendoNetwork/nex-protocols-go/v2/ticket-granting"
	"github.com/Protarium-Network/mc-wiiu/globals"
)

var AuthenticationServer *nexgo.PRUDPServer
var AuthenticationEndpoint *nexgo.PRUDPEndPoint

func StartAuthenticationServer() {
	AuthenticationServer = nexgo.NewPRUDPServer()

	// Wrong value = 106-0502 / endless CONNECT retransmit.
	// LegacyConnectionSignature=True only if the NEX version is lower than 3.2.0.
	// Minecraft Wii U is NEX 3.10.0, so it must be false.
	AuthenticationServer.PRUDPV1Settings.LegacyConnectionSignature = globals.LegacyConnectionSignature

	AuthenticationEndpoint = nexgo.NewPRUDPEndPoint(1)
	AuthenticationEndpoint.ServerAccount = globals.AuthenticationServerAccount
	AuthenticationEndpoint.AccountDetailsByPID = globals.AccountDetailsByPID
	AuthenticationEndpoint.AccountDetailsByUsername = globals.AccountDetailsByUsername
	AuthenticationServer.BindPRUDPEndPoint(AuthenticationEndpoint)

	AuthenticationServer.LibraryVersions.SetDefault(nexgo.NewLibraryVersion(globals.NEXMajor, globals.NEXMinor, globals.NEXPatch))
	AuthenticationServer.AccessKey = globals.AccessKey

	// Structure headers are used by NEX 3.5.0 and newer (Minecraft is 3.10.0).
	AuthenticationServer.ByteStreamSettings.UseStructureHeader = true

	AuthenticationEndpoint.OnData(func(packet nexgo.PacketInterface) {
		request := packet.RMCMessage()
		if request == nil {
			return
		}
		pid := uint64(packet.Sender().PID())
		fmt.Printf("[MCU Auth] PID=%d protocol=0x%02X method=0x%02X\n", pid, request.ProtocolID, request.MethodID)
	})

	ticketGrantingProtocol := ticket_granting.NewProtocol()
	AuthenticationEndpoint.RegisterServiceProtocol(ticketGrantingProtocol)
	commonTicketGrantingProtocol := common_ticket_granting.NewCommonProtocol(ticketGrantingProtocol)

	securePort, _ := strconv.Atoi(os.Getenv("PN_MCU_SECURE_PORT"))

	// Must stay short (~15 chars): the retail binary truncates this field
	// into a small fixed-size buffer, so use a bare host, not a subdomain.
	secureHost := os.Getenv("PN_MCU_SECURE_HOST")
	if secureHost == "" {
		secureHost = "localhost"
	}

	// string: prudps:/address=192.168.0.1;port=8081;CID=1;PID=2;sid=1;stream=10;type=2
	secureStationURL := types.NewStationURL("")
	secureStationURL.SetURLType(constants.StationURLPRUDPS)
	secureStationURL.SetAddress(secureHost)
	secureStationURL.SetPortNumber(uint16(securePort))
	secureStationURL.SetConnectionID(1)
	secureStationURL.SetPrincipalID(types.NewPID(2))
	secureStationURL.SetStreamID(1)
	secureStationURL.SetStreamType(constants.StreamTypeRVSecure)
	secureStationURL.SetType(uint8(constants.StationURLFlagPublic))

	buildName := os.Getenv("PN_MCU_BUILD_NAME")

	commonTicketGrantingProtocol.ValidateLoginData = globals.ValidateLoginData
	commonTicketGrantingProtocol.SecureStationURL = secureStationURL
	commonTicketGrantingProtocol.BuildName = types.NewString(buildName)
	commonTicketGrantingProtocol.SecureServerAccount = globals.SecureServerAccount

	port, _ := strconv.Atoi(os.Getenv("PN_MCU_AUTH_PORT"))
	globals.Logger.Successf("[MCU] Authentication server listening on UDP %d", port)
	AuthenticationServer.Listen(port)
}
