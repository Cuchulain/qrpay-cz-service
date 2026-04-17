package main

import (
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/dundee/qrpay"
)

var nonNumericRe = regexp.MustCompile(`[^0-9,.]`)

// czechAccountToIBAN converts Czech bank account number to IBAN.
// account format: "prefix-number/bankCode" or "number/bankCode"
func czechAccountToIBAN(account string) (string, error) {
	// Split on "/" to get bankCode
	slashParts := strings.SplitN(account, "/", 2)
	if len(slashParts) != 2 {
		return "", fmt.Errorf("invalid account format, expected number/bankCode: %q", account)
	}
	bankCode := strings.TrimSpace(slashParts[1])

	// Split the account number part on "-" to separate optional prefix
	numberPart := slashParts[0]
	dashParts := strings.SplitN(numberPart, "-", 2)

	var prefix, accountNumber string
	if len(dashParts) == 2 {
		prefix = strings.TrimSpace(dashParts[0])
		accountNumber = strings.TrimSpace(dashParts[1])
	} else {
		prefix = "0"
		accountNumber = strings.TrimSpace(dashParts[0])
	}

	// BBAN: bankCode(4) + prefix(6) + accountNumber(10)
	bban := fmt.Sprintf("%04s%06s%010s", bankCode, prefix, accountNumber)

	// Build numeric string: BBAN + "CZ"(12,35) + "00"(placeholder check digits)
	// C = 12, Z = 35
	numericStr := bban + "123500"

	n := new(big.Int)
	if _, ok := n.SetString(numericStr, 10); !ok {
		return "", fmt.Errorf("failed to parse numeric IBAN string: %q", numericStr)
	}

	mod := new(big.Int).Mod(n, big.NewInt(97))
	check := 98 - mod.Int64()

	return fmt.Sprintf("CZ%02d%s", check, bban), nil
}

func handler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	account := q.Get("account")
	amountRaw := q.Get("amount")
	currency := q.Get("currency")
	vs := q.Get("vs")
	ks := q.Get("ks")
	ss := q.Get("ss")
	message := q.Get("message")

	log.Printf("REQUEST: account=%s amount=%s currency=%s vs=%s ks=%s ss=%s message=%s",
		account, amountRaw, currency, vs, ks, ss, message)

	if account == "" {
		http.Error(w, "missing 'account' parameter", http.StatusBadRequest)
		return
	}

	// Sanitize amount: keep only digits, comma, dot; normalise comma → dot
	amount := nonNumericRe.ReplaceAllString(amountRaw, "")
	amount = strings.ReplaceAll(amount, ",", ".")

	iban, err := czechAccountToIBAN(account)
	if err != nil {
		log.Printf("ERROR converting account to IBAN: %v", err)
		http.Error(w, "invalid account format", http.StatusBadRequest)
		return
	}

	log.Printf("IBAN: %s", iban)

	p := qrpay.NewSpaydPayment()
	if err := p.SetIBAN(iban); err != nil {
		log.Printf("ERROR SetIBAN: %v", err)
		http.Error(w, "invalid IBAN", http.StatusInternalServerError)
		return
	}
	if amount != "" {
		if err := p.SetAmount(amount); err != nil {
			log.Printf("WARN SetAmount: %v", err)
		}
	}
	if currency != "" {
		if err := p.SetCurrency(currency); err != nil {
			log.Printf("WARN SetCurrency: %v", err)
		}
	}
	if message != "" {
		if err := p.SetMessage(message); err != nil {
			log.Printf("WARN SetMessage: %v", err)
		}
	}
	if vs != "" {
		p.SetExtendedAttribute("vs", vs)
	}
	if ks != "" {
		p.SetExtendedAttribute("ks", ks)
	}
	if ss != "" {
		p.SetExtendedAttribute("ss", ss)
	}

	png, err := qrpay.GetQRCodeImage(p)
	if err != nil {
		log.Printf("ERROR generating QR image: %v", err)
		http.Error(w, "failed to generate QR code", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", handler)

	log.Printf("Starting qrpay service on :%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
