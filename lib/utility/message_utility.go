package utility

import (
	"fmt"
	"log"
	"net/url"

	"github.com/gorilla/websocket"
)

// SendMessage :
func SendMessage(pServerConnectHost string, pServerConnectPath string, pMessage string) (bool, string, error) {

	fmt.Println("SendMessage Start")

	u := url.URL{Scheme: "ws", Host: pServerConnectHost, Path: pServerConnectPath}
	log.Printf("connecting to %s", u.String())

	sws, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return false, "", err
	}
	defer sws.Close()

	sws.WriteMessage(websocket.TextMessage, []byte(pMessage))
	sws.Close()

	return true, "", nil

}
