package utils

import (
	"os"

	"github.com/mdp/qrterminal/v3"
)

// GenerateQRCode generates a QR code in the terminal for the given data
// The QR code will be displayed using ASCII characters suitable for terminal output
// Uses Low error correction level by default
func GenerateQRCode(data string) {
	qrterminal.Generate(data, qrterminal.L, os.Stdout)
}

// GenerateQRCodeMedium generates a QR code with Medium error correction level
func GenerateQRCodeMedium(data string) {
	qrterminal.Generate(data, qrterminal.M, os.Stdout)
}

// GenerateQRCodeCompact generates a compact QR code (smaller, less detailed)
func GenerateQRCodeCompact(data string) {
	qrterminal.GenerateWithConfig(data, qrterminal.Config{
		Level:     qrterminal.M,
		Writer:    os.Stdout,
		BlackChar: qrterminal.BLACK,
		WhiteChar: qrterminal.WHITE,
		QuietZone: 1,
	})
}

// GenerateQRCodeWithConfig generates a QR code with full custom configuration
// This gives you complete control over the QR code appearance
func GenerateQRCodeWithConfig(data string, config qrterminal.Config) {
	qrterminal.GenerateWithConfig(data, config)
}
