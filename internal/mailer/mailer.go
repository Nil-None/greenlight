package mailer

import (
	"bytes"
	"embed"
	"github.com/go-mail/mail/v2"
	"text/template"
	"time"
)

// declare a new variable with the type of `embed.FS` to hold our email templates
// format is `//go:embed <path>` immediately above the variable declaration

//go:embed "templates"
var templateFS embed.FS

// Mailer Define a Mailer struct which contains a mail.Dialer instance and the sender information for
// your emails fore:
type Mailer struct {
	dialer *mail.Dialer // github.com/go-mail/mail/v2
	sender string
}

func New(host string, port int, username string, password string, sender string) Mailer {
	// Initialize a new mail.Dialer instance with the provided SMTP server details
	dialer := mail.NewDialer(host, port, username, password)
	dialer.Timeout = 5 * time.Second
	return Mailer{
		dialer: dialer,
		sender: sender,
	}
}

// Send Define a `Send()` method on the Mailer type which takes the recipient's email address
// as the first parameter
func (m Mailer) Send(recipient, templateFile string, data any) error {
	tmpl, err := template.New("email").ParseFS(templateFS, "templates/"+templateFile)
	if err != nil {
		return err
	}

	// Execute the template named `subject`, passing in the dynamic data and storing
	// the result in a `bytes.Buffer` variable
	subject := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(subject, "subject", data)
	if err != nil {
		return err
	}

	// Follow the same pattern to execute the plainbBody template
	plainBody := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(plainBody, "plainBody", data)
	if err != nil {
		return err
	}

	// Add likewise with the htmlBody template
	htmlBody := new(bytes.Buffer)
	err = tmpl.ExecuteTemplate(htmlBody, "htmlBody", data)
	if err != nil {
		return err
	}

	// Create a new mail.Message instance
	message := mail.NewMessage()
	message.SetHeader("From", m.sender)
	message.SetHeader("To", recipient)
	message.SetHeader("Subject", subject.String())
	message.SetBody("text/plain", plainBody.String())
	message.AddAlternative("text/html", htmlBody.String())

	// call the DialAndSend() method on the mail.Dialer instance
	err = m.dialer.DialAndSend(message)
	if err != nil {
		return err
	}
	return nil
}
