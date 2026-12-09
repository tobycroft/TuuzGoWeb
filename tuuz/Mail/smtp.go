package Mail

import (
	"errors"
	"net/smtp"
	"strings"
)

type Mailer struct {
	Host     string
	User     string
	Password string
	To       string
	Title    string
	Content  string
}

// sanitizeHeader 去掉 CRLF，防止业务把用户输入拼进来时注入额外邮件头
// （例如追加 Bcc 把邮件偷偷转发给攻击者）。
func sanitizeHeader(v string) string {
	v = strings.ReplaceAll(v, "\r", "")
	v = strings.ReplaceAll(v, "\n", "")
	return strings.TrimSpace(v)
}

// parseRecipients 兼容历史上用分号分隔多个收件人的调用方式。
func parseRecipients(to string) ([]string, error) {
	parts := strings.Split(to, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = sanitizeHeader(p)
		if p == "" {
			continue
		}
		// 收件人地址里不应再有 < > 之外的头注入字符；这里只做基本约束。
		if strings.ContainsAny(p, "<>") {
			return nil, errors.New("收件人地址格式错误")
		}
		out = append(out, p)
	}
	if len(out) == 0 {
		return nil, errors.New("收件人不能为空")
	}
	return out, nil
}

func buildMessage(user, to, title, content string) ([]byte, []string, error) {
	recipients, err := parseRecipients(to)
	if err != nil {
		return nil, nil, err
	}
	user = sanitizeHeader(user)
	title = sanitizeHeader(title)

	var b strings.Builder
	b.WriteString("To: ")
	b.WriteString(strings.Join(recipients, ", "))
	b.WriteString("\r\nFrom: <")
	b.WriteString(user)
	b.WriteString(">\r\nSubject: ")
	b.WriteString(title)
	b.WriteString("\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n")
	b.WriteString(content)
	return []byte(b.String()), recipients, nil
}

func Send(host, user, password, to, title, content string) error {
	msg, recipients, err := buildMessage(user, to, title, content)
	if err != nil {
		return err
	}
	auth := smtp.PlainAuth("", user, password, host)
	return smtp.SendMail(host, auth, user, recipients, msg)
}

func (mail *Mailer) SendMail() error {
	return Send(mail.Host, mail.User, mail.Password, mail.To, mail.Title, mail.Content)
}
