package api

import (
	"errors"

	"github.com/twilio/twilio-go"
	twilioApi "github.com/twilio/twilio-go/rest/verify/v2"
)

var client *twilio.RestClient = twilio.NewRestClientWithParams(twilio.ClientParams{
	Username: envAccountSID(),
	Password: envAccountAuthToken(),
})

func (app *Config) twilioSendOTP(phoneNumber string) (string, error) {
	params := &twilioApi.CreateVerificationParams{}
	params.SetTo(phoneNumber)
	params.SetChannel("sms")

	res, err := client.VerifyV2.CreateVerification(envAccountServiceID(), params)
	if err != nil {
		return "", err
	}

	return *res.Sid, nil
}

func (app *Config) twilioVerifyOTP(phoneNumber, code string) error {
	params := &twilioApi.CreateVerificationCheckParams{}
	params.SetTo(phoneNumber)
	params.SetCode(code)

	res, err := client.VerifyV2.CreateVerificationCheck(envAccountServiceID(), params)
	if err != nil {
		return err
	}


	if *res.Status != "approved"{
		return errors.New("not a valid code")
	}
	return  nil
}
