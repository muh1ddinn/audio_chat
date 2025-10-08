package config

import (
	"fmt"
	"os"
)

const (
	ERR_INFORMATION     = "The server has received the request and is continuing the proccess "
	SUCCESS             = "The request was successful"
	ERR_REDIRECTION     = "You have been redirected and the completion of the request requires further action"
	ERR_BADREQUEST      = "Bad request"
	ERR_INTERNAL_SERVER = "While the request appears to be valid, the server could not complete the request"
	USER_ROLE           = "user"
	ADMIN_ROLE          = "admin"
	STATUS_NEW          = "new"
	STATUS_On_LIVE      = "live"
	STATUS_FINISHED     = "finished"
)

var SignedKey = []byte(os.Getenv("JWT_SECRET"))

func PrintSignedKey() {
	fmt.Println(SignedKey)
}
