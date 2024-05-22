package bizopenservice

import (
	bcncommon "bcapi/com/bizconst/common"
	"bcapi/lib/utility"
	"github.com/gin-gonic/gin"
	"github.com/markbates/goth/gothic"
	"html/template"
	"log"
	"reflect"
)

func init() {
}

func SocLgnClb() {

}

func SocJnClb(c *gin.Context) {
	res := c.Writer
	req := c.Request
	user, err := gothic.CompleteUserAuth(res, req)
	if !reflect.ValueOf(user).IsZero() {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "@@@@@@@@@ AUTH callback", "provider : ", user.Provider,
			"\nlocation : ", user.Location,
			"\nfirstname : ", user.FirstName,
			"\nlastname : ", user.LastName,
			"\nname : ", user.Name,
			"\nnickname : ", user.NickName,
			"\naccessToken : ", user.AccessToken,
			"\nexpiresAt : ", user.ExpiresAt,
			"\nidToken : ", user.IDToken,
			"\nrefreshToken : ", user.RefreshToken,
			"\nstate : ", gothic.GetState(req),
		)
	}
	if err != nil {
		utility.PrintLog(nil, bcncommon.SystemLogDebug, "CALLBACK -> CompleteUserAuth.err : ", err.Error())
		log.Println(res, err)
		return
	}
	t, _ := template.New("foo").Parse(userTemplate)
	err = t.Execute(res, user)
	if err != nil {
		return
	}
}
