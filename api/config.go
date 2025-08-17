package api

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func envAccountSID() string {
	fmt.Println(godotenv.Unmarshal(".env"))

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalln(err)
		log.Fatal("error loading .env file")
	}

	return os.Getenv("TWILIO_ACCOUNT_SID")
}

func envAccountServiceID() string {
	fmt.Println(godotenv.Unmarshal(".env"))

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalln(err)
		log.Fatal("error loading .env file")
	}

	return os.Getenv("TWILIO_SERVICE_ID")
}

func envAccountAuthToken() string {
	fmt.Println(godotenv.Unmarshal(".env"))

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalln(err)
		log.Fatal("error loading .env file")
	}

	return os.Getenv("TWILIO_AUTH_TOKEN")
}
