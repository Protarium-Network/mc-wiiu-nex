package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/PretendoNetwork/plogger-go"

	"github.com/Protarium-Network/mc-wiiu/globals"
)

func requiredEnv(name string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		globals.Logger.Errorf("%s environment variable not set", name)
		os.Exit(1)
	}
	return value
}

func requiredPort(name string) {
	value := requiredEnv(name)
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		globals.Logger.Errorf("%s is not a valid UDP port: %s", name, value)
		os.Exit(1)
	}
}

func init() {
	globals.Logger = plogger.NewLogger()

	if err := godotenv.Load(); err != nil {
		globals.Logger.Warning("Error loading .env file")
	}

	globals.Debug = os.Getenv("PN_MCU_DEBUG") == "1"
	if globals.Debug {
		globals.Logger.Warning("Debug logging is enabled (PN_MCU_DEBUG=1)")
	}

	if kerberos := strings.TrimSpace(os.Getenv("PN_MCU_KERBEROS_PASSWORD")); kerberos != "" {
		globals.KerberosPassword = kerberos
	} else {
		// Random per-run password, like minecraft-wiiu: nothing needs it to be stable.
		random := make([]byte, 0x10)
		if _, err := rand.Read(random); err != nil {
			globals.Logger.Critical("Error generating Kerberos password")
			os.Exit(1)
		}
		globals.KerberosPassword = hex.EncodeToString(random)
		globals.Logger.Warning("PN_MCU_KERBEROS_PASSWORD not set, using a random password for this run")
	}

	globals.LocalAuthMode = os.Getenv("PN_MCU_LOCAL_MODE") == "1"
	if globals.LocalAuthMode {
		globals.Logger.Warning("Local mode is enabled; use it only in an isolated preservation environment")
	} else {
		var err error
		globals.NEXTokenAESKey, err = hex.DecodeString(requiredEnv("PN_MCU_NEX_TOKEN_AES_KEY"))
		if err != nil || len(globals.NEXTokenAESKey) != 32 {
			globals.Logger.Critical("PN_MCU_NEX_TOKEN_AES_KEY must be a 64-character hexadecimal AES-256 key")
			os.Exit(1)
		}
		globals.NEXPasswordSecret, err = hex.DecodeString(requiredEnv("PN_MCU_NEX_PASSWORD_SECRET"))
		if err != nil || len(globals.NEXPasswordSecret) < 32 {
			globals.Logger.Critical("PN_MCU_NEX_PASSWORD_SECRET must be at least 32 bytes encoded as hexadecimal")
			os.Exit(1)
		}
	}

	globals.InitAccounts()

	requiredPort("PN_MCU_AUTH_PORT")
	requiredPort("PN_MCU_SECURE_PORT")
	requiredEnv("PN_MCU_SECURE_HOST")

	var err error
	globals.Postgres, err = sql.Open("postgres", requiredEnv("PN_MCU_POSTGRES_URI"))
	if err == nil {
		err = globals.Postgres.Ping()
	}
	if err != nil {
		globals.Logger.Criticalf("Failed to connect to Postgres: %v", err)
		os.Exit(1)
	}
}
