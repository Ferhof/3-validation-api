package Internal

import (
	"3-validation-api/Configs"
	"fmt"
	"net/http"
	"net/smtp"
	"os"

	"github.com/jordan-wright/email"
)

type VerifyStruct struct {
	Conf Configs.Config
}

func GetVerifyHandler(conf Configs.Config) VerifyStruct {
	return VerifyStruct{conf}
}

func (v VerifyStruct) Verify(w http.ResponseWriter, r *http.Request) {
	hash := "someHash"
	htmlString := "<h1>Verify link <a href='https://localhost:8080/verify/" + hash + "'></a></h1>"
	e := email.NewEmail()
	e.From = "Jordan Wright <test@gmail.com>"
	e.To = []string{"test@example.com"}
	e.Bcc = []string{"test_bcc@example.com"}
	e.Cc = []string{"test_cc@example.com"}
	e.Subject = "Awesome Subject"
	e.Text = []byte("Text Body is, of course, supported!")
	e.HTML = []byte(htmlString)
	e.Send("smtp.gmail.com:587", smtp.PlainAuth("", v.Conf.Email, v.Conf.Password, v.Conf.Address))

	os.Create("JSONhash")
	os.WriteFile("JSONhash", []byte(hash), 0777)
}

func (v VerifyStruct) Send(w http.ResponseWriter, r *http.Request) {
	hashFromFile, err := os.ReadFile("JSONhash")
	if err != nil {
		fmt.Println(err)
	}
	hashFromUrl := r.PathValue("hash")
	if string(hashFromFile) == hashFromUrl {
		fmt.Println("The hash is the same")
	} else {
		fmt.Println("The hash is not the same")
	}
}
