package services

import (
	"fmt"
	"math/rand"
	"net/smtp"
	"os"
	"time"
)

type VerifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
	Exp   time.Time
}

func SendEmail(user VerifyRequest) error {
	from := os.Getenv("SMTP_USER")
	pass := os.Getenv("SMTP_PASS")
	to := user.Email
	code := GenerateCode()
	user.Code = code

	msg := []byte(
		"Subject: Verification Code\r\n" +
			"\r\n" +
			"Your OTP is: " + code + "\r\n",
	)

	auth := smtp.PlainAuth("", from, pass, "smtp.gmail.com")

	return smtp.SendMail(
		"smtp.gmail.com:587",
		auth,
		from,
		[]string{to},
		msg,
	)
}

// GenerateCode return string of 6 digit code
func GenerateCode() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}
