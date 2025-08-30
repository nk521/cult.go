package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	original_log "github.com/charmbracelet/log"
	"github.com/nk521/cult.go/pkg/cult"
	"github.com/spf13/cobra"
)

var forceLogin bool

var log *original_log.Logger = original_log.NewWithOptions(os.Stderr, original_log.Options{
	ReportCaller:    true,
	ReportTimestamp: true,
	TimeFormat:      time.RFC822Z,
})

var loginInfoPath string = "./cult.json"
var C *cult.Cult = cult.NewCult("")

func saveJSON() error {
	f, err := os.Create(loginInfoPath)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ") // pretty print
	return enc.Encode(C)
}

func loadJSON() error {
	f, err := os.Open(loginInfoPath)
	if err != nil {
		return err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	return dec.Decode(C)
}

func alreadyLoggedIn() bool {
	loadJSON()

	if C.Session != nil && C.Session.At != "" {
		return true
	}

	C = &cult.Cult{}
	return false
}

func raiseIfNotAlreadyLoggedIn() {
	if !alreadyLoggedIn() {
		log.Fatalf("No user is logged in!")
	}
}

func main() {
	var rootCmd = &cobra.Command{
		Use:   "cult",
		Short: "Interact with cult.fit's QR APIs",
	}

	// Subcommands
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(qrCmd)
	rootCmd.AddCommand(uqrCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

var loginCmd = &cobra.Command{
	Use:   "login [phone]",
	Short: "Login to cult.fit with provided phone number",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		defer saveJSON()

		phone := args[0]
		var err error

		if alreadyLoggedIn() && !forceLogin {
			log.Errorf("User already logged in. Pass `--force/-f` to force a login.")
			os.Exit(-1)
		}

		if forceLogin {
			log.Infof("Forcing a login ...")
			err = os.Remove(loginInfoPath)
			if err != nil {
				log.Error(err)
			}
		}

		C = cult.NewCult(phone)

		log.Infof("Logging in with phone: %s\n", phone)
		err = C.LoginPreOTP()
		if err != nil {
			log.Fatal(err)
		}

		var otp string
		fmt.Print("Enter OTP: ")
		fmt.Scanln(&otp)

		err = C.LoginPostOTP(otp)
		if err != nil {
			log.Fatal(err)
		}
		log.Info("Successfully logged in!")
	},
}

func init() {
	loginCmd.Flags().BoolVarP(&forceLogin, "force", "f", false, "Force login (override existing session)")
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout from cult.fit",
	Run: func(cmd *cobra.Command, args []string) {
		defer saveJSON()
		raiseIfNotAlreadyLoggedIn()

		C.Logout()
		C = &cult.Cult{}
		log.Info("Successfully logged out!")
	},
}

var qrCmd = &cobra.Command{
	Use:   "qr",
	Short: "Generate an universal entry QR code",
	Run: func(cmd *cobra.Command, args []string) {
		raiseIfNotAlreadyLoggedIn()

		qr, err := C.GetQr()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("QR               : %s\n", qr.QRCodeInfo.QRCodeString)
		fmt.Printf("Refresh Url      : %s\n", qr.QRCodeInfo.RefreshURL)
		fmt.Printf("Refresh Interval : %d\n", qr.QRCodeInfo.RefreshInterval)
		fmt.Println()
		fmt.Printf("Run with `uqr %s` to get refresh QR.\n", qr.QRCodeInfo.RefreshURL)
	},
}

var uqrCmd = &cobra.Command{
	Use:   "uqr [refreshPath]",
	Short: "Refresh QR code given by `qr` command",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		refreshPath := args[0]
		raiseIfNotAlreadyLoggedIn()

		refresh_qr, err := C.RefreshQr(refreshPath)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("QR       : %s\n", refresh_qr.QRString)
		fmt.Printf("Validity : %d\n", refresh_qr.ValidityTimInSecs)
	},
}
