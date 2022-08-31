// Package bizmafiaservice
//클라이언트 : 마피아 앱
//마피아 서버 : 마피아 API 서버
//공급자 : 카카오, 구글, 애플 등
//회원가입 프로세스
//1. [클라이언트 -> 마피아 서버] 클라이언트에서 소셜 로그인/가입 후 소셜 공급자에게 상태값(state)을 전달하고 인증코드(authentication)을 요청하여 인증코드를 발급받음
//2. [클라이언트 -> 마피아 서버] 클라이언트는 마피아 서버에 state, authenticate code를 전달하면서 인가(authorization)와 엑세스토큰(access token)을 요청함
//3. [마피아 서버] 소셜 공급사에 엑세스토큰을 요청하여 받은 후 마피아 회원가입 처리(회원 가입은 되었지만 회원상태가 가입완료가 아님에 주의)
//3-1. 앱세션토큰을 검사
//3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
//3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
//3-4. 엑세스토큰으로 회원정보를 조회
//3-5. 회원상태코드에 따라 수행
//3-5-1. 회원탈퇴 : 7일 경과 유무 확인. 경과시 가입처리. 미경과시 상태메시지 반환
//3-5-2. 회원정지, 휴면 : 상태메시지 반환
//3-5-3. 기타 상태 메시지 반환
//3-6. 회원 등록절차
//3-6-1. [DB] 회원등록
//3-6-2. [DB] 회원소셜정보등록
//3-6-3. [DB] 디바이스정보등록 또는 수정
//3-6-4. [Redis] 기존 앱세션토큰 삭제
//3-6-5. [Redis] 앱세션토큰 저장
//3-6-6. 회원상태값 변경 - 소셜인증완료
//--------3-6-7. [DB] 회원로그인 이력 저장 -> 로그인이 아니기에 저장하면 안됨 핀번호가 저장되면 로그인이 완료되므로 그 때 이력을 저장
//3-6-8. 소셜 엑세스트큰 반환
//4. [클라이언트 -> 마피아 서버] SMS 본인인증 정보 요청 및 인증요청키 반환
//4-1. .....
//5. [클라이언트 -> 마피아 서버] SMS 본인인증
//5-1. 세션토큰 검사
//5-2. .....
//6. [클라이언트 -> 마피아 서버] 관심분야 등록
//6-1. 관심분야 저장 및 회원상태값 변경
//7. [클라이언트 -> 마피아 서버] 닉네임 저장
//7-1. 닉네임 저장 및 회원상태값 변경
//8. [클라이언트 -> 마피아 서버] 핀번호 저장 --> 회원가입 완료
//8-1. 핀번호 저장 및 회원상태값 "" 빈 값 처리
//8-2. [DB] 회원로그인 이력 저장
//회원로그인 프로세스
//1. [클라이언트 -> 마피아 서버] 클라이언트에서 소셜 로그인/가입 후 소셜 공급자에게 상태값(state)을 전달하고 인증코드(authentication)을 요청하여 인증코드를 발급받음
//2. [클라이언트 -> 마피아 서버] 클라이언트는 마피아 서버에 state, authenticate code를 전달하면서 인가(authorization)와 엑세스토큰(access token)을 요청함
//3. [마피아 서버] 소셜 공급사에 엑세스토큰을 요청하여 받은 후 마피아 회원 로그인 처리
//3-1. 앱세션토큰을 검사
//3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
//3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
//3-4. 엑세스토큰으로 회원정보를 조회
//3-5. 회원상태코드에 따라 수행
//3-5-1. 회원탈퇴 : 7일 경과 유무 확인. 경과시 탈퇴 7일 경과 메시지 반환. 미경과시 탈퇴상태메시지 반환
//3-5-2. 회원정지, 휴면 : 상태메시지 반환
//3-5-3. 기타 상태 메시지 반환
//3-6. [DB] 로그인 이력 저장
//3-7. [DB] 디바이스정보 일치 여부확인 후 수정
//3-8. [Redis] 기존 앱세션토큰 삭제
//3-9. [Redis] 앱세션토큰 저장
//4. [마피아 서버 -> 클라이언트] 엑세스 토큰 반환
package bizmafiaservice

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	bcncommon "bcapi/com/bizconst/common"
	bcnmafiacart "bcapi/com/bizconst/mafia/cart"
	bcnmafiacommon "bcapi/com/bizconst/mafia/common"
	bcnmafiamem "bcapi/com/bizconst/mafia/mem"
	bmlmafiacommon "bcapi/com/bizmodels/mafia/common"
	bmlmafiamem "bcapi/com/bizmodels/mafia/mem"
	dbmlcommon "bcapi/database/dbmodels/common"
	dbmlmafiamem "bcapi/database/dbmodels/mafia/mem"
	"bcapi/lib/utility"

	"github.com/golang-jwt/jwt/v4"
	"github.com/lestrrat-go/jwx/jwk"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/apple"
	"github.com/markbates/goth/providers/google"
	"github.com/markbates/goth/providers/kakao"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// 소셜 인증 공급자의 공통코드와 공급자명
	providersName = map[string]string{
		"MB00400001": "kakao",
		"MB00400002": "apple",
		"MB00400003": "google",
	}
	// 소셜 인증 공급자별 로그인 구분 코드
	providerLoginDvCd = map[string]string{
		"kakao":  "MB00400001",
		"apple":  "MB00400002",
		"google": "MB00400003",
	}
	// 소셜 로그인 성공여부의 코드
	stLoginSocial = map[string]string{
		"Y": "MB00300001",
		"N": "MB00300002",
	}
	// 회원상태코드 메시지
	stMsgMmb = map[string]string{
		"":           "비회원",
		"MB00500001": "소셜인증완료",
		"MB00500002": "sms인증완료",
		"MB00500003": "관심분야등록완료",
		"MB00500004": "닉네임등록완료",
		"MB00500005": "핀번호설정완료(회원등록완료)",
		"MB00500006": "회원상태정지",
		"MB00500007": "회원상태탈퇴",
		"MB00500008": "회원상태휴면",
	}
)

// User 소셜 회원정보
type User struct {
	RawData           map[string]interface{}
	Provider          string
	Email             string
	Name              string
	FirstName         string
	LastName          string
	NickName          string
	Description       string
	UserID            string
	AvatarURL         string
	Location          string
	AccessToken       string
	AccessTokenSecret string
	RefreshToken      string
	ExpiresAt         time.Time
	IDToken           string
}

// GetSocFetchUsr 소셜 공급자별 사용자정보 가져오기
// @Summary : 소셜 유저정보를 가져오고 엑세스토큰을 반환
// @Description : 앱에서 소셜 상태정보(소셜 인증코드 요청 때 전달했떤 status)와 인증코드로 소셜엑세스토큰을 받은 후 백엔드로 요청파라미터로 소셜엑세스토큰을 이용하여 인증을 요청하면 소셜엑세스토큰을 이용하여 각 공급자별 유저정보를 가져옴
// @Param pRequest *bmlmafiamem.SocCertReq
// @Return enc *bmlmafiacommon.ErrNCode
func (usr *User) GetSocFetchUsr(pRequest *bmlmafiamem.SocCertReq) (enc *bmlmafiacommon.ErrNCode) {

	// 임의로 소셜인증을 건너뛸 때
	// TODO : 개발용 소스코드. 서비스 오픈시 삭제 예정
	if pRequest.SocialFake == "Y" {
		usr.Email = pRequest.SocialUserEmail
		usr.AccessToken = pRequest.SocCertCd
		usr.Provider = pRequest.SocialPrvd
		usr.UserID = "11111111"
		return nil
	}

	var (
		err      error
		provider goth.Provider
	)
	utility.SprintfLog(bcncommon.SystemLogDebug, "GetSocFetchUsr --> REQUEST", pRequest)
	usr.Provider = providersName[pRequest.MmbSocCertCd]

	switch {
	case strings.Compare(usr.Provider, "apple") == 0:
		var token *oauth2.Token

		type IDTokenClaims struct {
			jwt.StandardClaims
			AccessTokenHash string `json:"at_hash"`
			AuthTime        int    `json:"auth_time"`
			Email           string `json:"email"`
			IsPrivateEmail  bool   `json:"is_private_email,string"`
		}

		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> GetProvider()", err.Error())
			return enc.NewErrNCode(bcnmafiacommon.E001400001, errors.New(bcnmafiacommon.E001400001Msg))
		}
		p := provider.(*apple.Provider)

		if len(pRequest.SocCertCd) < 1 {
			// Data is not yet retrieved, since accessToken is still empty.
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> SocCertCd", "엑세스 토큰 누락으로 인증 요청할 수 없습니다.")
			return enc.NewErrNCode(bcnmafiacommon.E001400011, errors.New(bcnmafiacommon.E001400011Msg))
		}

		//s.AccessToken = token.AccessToken
		//s.RefreshToken = token.RefreshToken
		//s.ExpiresAt = token.Expiry

		if idToken := token.Extra("id_token"); idToken != nil {
			idToken, err := jwt.ParseWithClaims(idToken.(string), &IDTokenClaims{}, func(t *jwt.Token) (interface{}, error) {
				kid := t.Header["kid"].(string)
				claims := t.Claims.(*IDTokenClaims)
				vErr := new(jwt.ValidationError)
				if !claims.VerifyAudience(p.ClientId(), true) {
					vErr.Inner = fmt.Errorf("audience is incorrect")
					vErr.Errors |= jwt.ValidationErrorAudience
				}
				if !claims.VerifyIssuer(bcnmafiamem.AppleAudOrIss, true) {
					vErr.Inner = fmt.Errorf("issuer is incorrect")
					vErr.Errors |= jwt.ValidationErrorIssuer
				}
				if vErr.Errors > 0 {
					return nil, vErr
				}

				// per OpenID Connect Core 1.0 §3.2.2.9, Access Token Validation
				hash := sha256.Sum256([]byte(pRequest.SocCertCd))
				halfHash := hash[0:(len(hash) / 2)]
				encodedHalfHash := base64.RawURLEncoding.EncodeToString(halfHash)
				if encodedHalfHash != claims.AccessTokenHash {
					vErr.Inner = fmt.Errorf(`identity token invalid`)
					vErr.Errors |= jwt.ValidationErrorClaimsInvalid
					return nil, vErr
				}

				// get the public key for verifying the identity token signature
				set, err := jwk.Fetch(context.Background(), bcnmafiamem.AppleIdTokenVerificationKeyEndpoint, jwk.WithHTTPClient(p.Client()))
				if err != nil {
					return nil, err
				}
				selectedKey, found := set.LookupKeyID(kid)
				if !found {
					return nil, errors.New("could not find matching public key")
				}
				pubKey := &rsa.PublicKey{}
				err = selectedKey.Raw(pubKey)
				if err != nil {
					return nil, err
				}
				return pubKey, nil
			})
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ew(jwt.ValidationError)", err.Error())
				return enc.NewErrNCode(bcnmafiacommon.E001400012, errors.New(bcnmafiacommon.E001400012Msg))
			}

			usr.Email = idToken.Claims.(*IDTokenClaims).Email
			usr.UserID = idToken.Claims.(*IDTokenClaims).Subject
		}
		return enc.NewErrNCode("", err)
	case strings.Compare(usr.Provider, "google") == 0:
		var (
			response      *http.Response
			responseBytes []byte
		)

		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> GetProvider()", err.Error())
			return enc.NewErrNCode(bcnmafiacommon.E001400001, errors.New(bcnmafiacommon.E001400001Msg))
		}
		p := provider.(*google.Provider)

		if len(pRequest.SocCertCd) < 1 {
			// Data is not yet retrieved, since accessToken is still empty.
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> SocCertCd", "엑세스 토큰 누락으로 인증 요청할 수 없습니다.")
			return enc.NewErrNCode(bcnmafiacommon.E001400011, errors.New(bcnmafiacommon.E001400011Msg))
		}

		response, err = p.Client().Get(bcnmafiamem.GoogleEndpointProfile + "?access_token=" + url.QueryEscape(pRequest.SocCertCd))
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> Get(bcnmafiamem.GoogleEndpointProfile)", pRequest.SocCertCd)
			return enc.NewErrNCode(bcnmafiacommon.E001400013, errors.New(bcnmafiacommon.E001400013Msg))
		}
		defer response.Body.Close()

		if response.StatusCode != http.StatusOK {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "google", response.StatusCode))
			return enc.NewErrNCode(bcnmafiacommon.E001400014, errors.New(bcnmafiacommon.E001400014Msg))
		}

		responseBytes, err = ioutil.ReadAll(response.Body)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400015, errors.New(bcnmafiacommon.E001400015Msg))
		}
		utility.SprintfLog(bcncommon.SystemLogDebug, "googleUser responseBytes", responseBytes)

		type googleUser struct {
			ID        string `json:"id"`
			Email     string `json:"email"`
			Name      string `json:"name"`
			FirstName string `json:"given_name"`
			LastName  string `json:"family_name"`
			Link      string `json:"link"`
			Picture   string `json:"picture"`
		}

		var u googleUser
		if err = json.Unmarshal(responseBytes, &u); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> json.Unmarshal(responseBytes, &u)", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400016, errors.New(bcnmafiacommon.E001400016Msg))
		}

		// Extract the user data we got from Google into our goth.User.
		usr.Name = u.Name
		usr.FirstName = u.FirstName
		usr.LastName = u.LastName
		usr.NickName = u.Name
		usr.Email = u.Email
		usr.AvatarURL = u.Picture
		usr.UserID = u.ID
		// Google provides other useful fields such as 'hd'; get them from RawData
		if err := json.Unmarshal(responseBytes, &usr.RawData); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> json.Unmarshal(responseBytes, &usr.RawData)", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400016, errors.New(bcnmafiacommon.E001400016Msg))
		}

		return enc.NewErrNCode("", err)
	case strings.Compare(usr.Provider, "kakao") == 0:
		var (
			c        *http.Client
			req      *http.Request
			response *http.Response
			bits     []byte
		)

		provider, err = goth.GetProvider(usr.Provider)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> GetProvider()", err.Error())
			return enc.NewErrNCode(bcnmafiacommon.E001400001, errors.New(bcnmafiacommon.E001400001Msg))
		}
		p := provider.(*kakao.Provider)

		if len(pRequest.SocCertCd) < 1 {
			// Data is not yet retrieved, since accessToken is still empty.
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> SocCertCd", "엑세스 토큰 누락으로 인증 요청할 수 없습니다.")
			return enc.NewErrNCode(bcnmafiacommon.E001400011, errors.New(bcnmafiacommon.E001400011Msg))
		}

		c = p.Client()
		req, err = http.NewRequest("GET", bcnmafiamem.KakaoEndpointUser, nil)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> bcnmafiamem.KakaoEndpointUser", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400013, errors.New(bcnmafiacommon.E001400013Msg))
		}

		req.Header.Add("Authorization", "Bearer "+pRequest.SocCertCd)

		response, err = c.Do(req)
		if err != nil {
			if response != nil {
				response.Body.Close()
			}
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> req", req)
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> c.Do(req)", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400013, errors.New(bcnmafiacommon.E001400013Msg))
		}

		if response.StatusCode != http.StatusOK {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> response.StatusCode", fmt.Errorf("%s responded with a %d trying to fetch user information", "kakao", response.StatusCode))
			return enc.NewErrNCode(bcnmafiacommon.E001400014, errors.New(bcnmafiacommon.E001400014Msg))
		}

		bits, err = ioutil.ReadAll(response.Body)
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> ioutil.ReadAll(response.Body)", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400015, errors.New(bcnmafiacommon.E001400015Msg))
		}

		u := struct {
			ID         int `json:"id"`
			Properties struct {
				Nickname       string `json:"nickname"`
				ThumbnailImage string `json:"thumbnail_image"`
				ProfileImage   string `json:"profile_image"`
			} `json:"properties"`
			KakaoAccount struct {
				Email string `json:"email"`
			} `json:"kakao_account"`
		}{}

		if err = json.NewDecoder(bytes.NewReader(bits)).Decode(&u); err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> json.NewDecoder", err)
			return enc.NewErrNCode(bcnmafiacommon.E001400016, errors.New(bcnmafiacommon.E001400016Msg))
		}

		id := strconv.Itoa(u.ID)

		usr.NickName = u.Properties.Nickname
		usr.AvatarURL = u.Properties.ProfileImage
		usr.UserID = id
		usr.Email = u.KakaoAccount.Email

		return enc.NewErrNCode("", err)
	}
	return enc.NewErrNCode("", err)
}

// GetSocFetchUsrRaw 카카오 사용자정보 가져오기
// TODO : 개발용 소스코드. 서비스 오픈시 삭제 예정
func (usr *User) GetSocFetchUsrRaw(acsTkn string, socCertCd string) (enc *bmlmafiacommon.ErrNCode) {
	token := "Bearer " + acsTkn

	client := &http.Client{}

	// 카카오 유저 정보 가져오기
	//req, _ := http.NewRequest("GET", "https://kapi.kakao.com/v1/api/talk/profile", nil)
	req, _ := http.NewRequest("GET", bcnmafiamem.KakaoEndpointUser, nil)

	req.Header.Set("Host", "kapi.kakao.com")
	req.Header.Set("Authorization", token)

	// naver user
	//req, _ := http.NewRequest("GET", "https://openapi.naver.com/v1/nid/me", nil)
	//
	//req.Header.Set("Host", "openapi.naver.com")
	//req.Header.Set("Pragma", "no-cache")
	//req.Header.Set("Authorization", token)
	//req.Header.Set("Accept", "*/*")

	fmt.Println(req)

	res, err := client.Do(req)

	if err != nil {
		fmt.Println(err)
		return enc.NewErrNCode("", err)
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("ReadAll: %s\n", err)
		return enc.NewErrNCode("", err)
	}

	fmt.Println(res)
	fmt.Printf("parseResponseBody: \n%s\n", string(body))

	u := struct {
		ID         int `json:"id"`
		Properties struct {
			Nickname       string `json:"nickname"`
			ThumbnailImage string `json:"thumbnail_image"`
			ProfileImage   string `json:"profile_image"`
		} `json:"properties"`
		KakaoAccount struct {
			Email string `json:"email"`
		} `json:"kakao_account"`
	}{}

	if err = json.NewDecoder(bytes.NewReader(body)).Decode(&u); err != nil {
		return enc.NewErrNCode("", err)
	}
	utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> u", u)

	id := strconv.Itoa(u.ID)
	utility.SprintfLog(bcncommon.SystemLogError, "GetSocFetchUsr() --> id", id)

	usr.NickName = u.Properties.Nickname
	usr.AvatarURL = u.Properties.ProfileImage
	usr.UserID = id
	usr.Email = u.KakaoAccount.Email

	return enc.NewErrNCode("", nil)
}

func init() {
	initAuthProviders() // 소셜 인증 관련 초기화
}

// initAuthProviders : 소셜 인증을 위한 초기화
// @Summary : goth 모듈에서 필요로 하는 설정
// @Description : 각 소셜 인증 공급자별 redirect url 및 인증에 필요한 키, 클라이언트 아이디 등을 초기화
// @Param
// @Return
func initAuthProviders() {
	/*
		key := "Secret-session-key" // Replace with your SESSION_SECRET or similar
		maxAge := 86400 * 30        // 30 days
		isProd := false             // Set to true when serving over https

		store := sessions.NewCookieStore([]byte(key))
		store.MaxAge(maxAge)
		store.Options.Path = "/"
		store.Options.HttpOnly = true // HttpOnly should always be enabled
		store.Options.Secure = isProd

		gothic.Store = store
	*/

	// 설정 파일에서 각 공급자별 정보를 가져옴
	authCnfgrn := utility.GetConfig()
	// redirect_uri
	appleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Apple.RdrtPath
	googleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Google.RdrtPath
	kakaoRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Kakao.RdrtPath
	utility.PrintLog(bcncommon.SystemLogTrace, "--> AUTH SERVICE URL", authCnfgrn.AuthConfig.SvcURL)
	utility.PrintLog(bcncommon.SystemLogTrace, "--> REDIRECT PATH", "APPLE", appleRedirectPath, "GOOGLE", googleRedirectPath, "KAKAO", kakaoRedirectPath)

	goth.UseProviders(
		apple.New(authCnfgrn.AuthConfig.AuthPrvds.Apple.Ky, authCnfgrn.AuthConfig.AuthPrvds.Apple.Secrt, appleRedirectPath, nil, apple.ScopeName, apple.ScopeEmail),
		google.New(authCnfgrn.AuthConfig.AuthPrvds.Google.Ky, authCnfgrn.AuthConfig.AuthPrvds.Google.Secrt, googleRedirectPath, "email", "profile"),
		kakao.New(authCnfgrn.AuthConfig.AuthPrvds.Kakao.Ky, authCnfgrn.AuthConfig.AuthPrvds.Kakao.Secrt, kakaoRedirectPath),
	)
}

// takeSocialToken : 소셜 로그인 후 엑세스토큰 및 기타 유저정보 가져오기
// @Summary : 소셜 유저정보를 가져오고 엑세스토큰을 반환
// @Description : 클라이언트로부터 받은 소셜 상태정보(소셜 인증코드 요청 때 전달했떤 status)와 인증코드로 소셜엑세스토큰을 요청하여 발급 받은 후 소셜엑세스토큰을 이용하여 유저정보를 가져옴
// @Param c *gin.Context, user *goth.User, pSocCertInfo *bmlmafiamem.SocCertReq
// @Return error
func takeSocialToken(pHttpReqNRes *bmlmafiamem.HttpReqNRes, pUser *goth.User, pRequest *bmlmafiamem.SocCertReq) (enc *bmlmafiacommon.ErrNCode) {

	// 임의로 소셜인증을 건너뛸 때
	if pRequest.SocialFake == "Y" {
		pUser.Email = pRequest.SocialUserEmail
		pUser.AccessToken = pRequest.SocCertCd
		pUser.Provider = pRequest.SocialPrvd
		return nil
	}

	// ---------------------------------------------------------
	// SNS 인증 후 유저정보 및 엑세스 토큰 가져오기. 통합 인증 패키지 사용 : https://github.com/markbates/goth
	// ---------------------------------------------------------
	var (
		q            url.Values
		params       url.Values
		provider     goth.Provider
		sess         goth.Session
		fetchUser    goth.User
		providerName string
		err          error
	)

	q = pHttpReqNRes.Req.URL.Query()
	// 공통코드에서 조회한 소셜 공급자명을 provider에 저장
	q.Add("provider", providersName[pRequest.MmbSocCertCd])
	// 카카오로부터 받은 code(인증 코드)
	q.Add("code", pRequest.SocCertCd)
	// 카카오로부터 받은 state
	q.Add("state", pRequest.SocCertStateInfo)
	pHttpReqNRes.Req.URL.RawQuery = q.Encode()

	// goth.provider가져오기
	provider, err = goth.GetProvider(providersName[pRequest.MmbSocCertCd])
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> GetProvider()", err.Error())
		return enc.NewErrNCode(bcnmafiacommon.E001400001, errors.New(bcnmafiacommon.E001400001Msg))
	}

	// state를 세션에 설정
	sess, err = provider.BeginAuth(pRequest.SocCertStateInfo)
	utility.PrintLog(bcncommon.SystemLogDebug, "sess %+v", &sess)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> BeginAuth()", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> pRequest.SocCertStateInfo", pRequest.SocCertStateInfo)
		authCnfgrn := utility.GetConfig()
		appleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Apple.RdrtPath
		googleRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Google.RdrtPath
		kakaoRedirectPath := authCnfgrn.AuthConfig.SvcURL + authCnfgrn.AuthConfig.AuthPrvds.Kakao.RdrtPath
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> appleRedirectPath", appleRedirectPath)
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> googleRedirectPath", googleRedirectPath)
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> kakaoRedirectPath", kakaoRedirectPath)
		return enc.NewErrNCode(bcnmafiacommon.E001400002, errors.New(bcnmafiacommon.E001400002Msg))
	}

	// 요청의 form 정보를 파라미터에 담기
	params = pHttpReqNRes.Req.URL.Query()
	if len(params.Encode()) < 1 && pHttpReqNRes.Req.Method == "POST" {
		err = pHttpReqNRes.Req.ParseForm()
		if err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> ParseForm()", err.Error())
			return enc.NewErrNCode(bcnmafiacommon.E001400003, errors.New(bcnmafiacommon.E001400003Msg))
		}
		params = pHttpReqNRes.Req.Form
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "params %+v", params)

	// 신규 엑세스토큰을 발행
	_, err = sess.Authorize(provider, params)
	if err != nil {
		enc = enc.NewErrNCode(bcnmafiacommon.E001400004, errors.New(bcnmafiacommon.E001400004Msg))
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> Authorize()", err.Error())
		if strings.Contains(err.Error(), "KOE320") {
			enc = enc.NewErrNCode(bcnmafiacommon.E001400010, errors.New(bcnmafiacommon.E001400010Msg))
		}
		return enc
	}

	// 세션에 정보 업데이트하기
	err = gothic.StoreInSession(providerName, sess.Marshal(), pHttpReqNRes.Req, pHttpReqNRes.Res)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> StoreInSession()", err.Error())
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> sess.Marshal()", sess.Marshal())
		return enc.NewErrNCode(bcnmafiacommon.E001400005, errors.New(bcnmafiacommon.E001400005Msg))
	}

	// 사용자정보 받아오기
	fetchUser, err = provider.FetchUser(sess)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> FetchUser()", err.Error())
		return enc.NewErrNCode(bcnmafiacommon.E001400006, errors.New(bcnmafiacommon.E001400006Msg))
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "AUTH SocCert %+v", fetchUser)

	pUser.Provider = fetchUser.Provider
	pUser.UserID = fetchUser.UserID
	pUser.Location = fetchUser.Location
	pUser.FirstName = fetchUser.FirstName
	pUser.LastName = fetchUser.LastName
	pUser.Email = fetchUser.Email
	pUser.Name = fetchUser.Name
	pUser.NickName = fetchUser.NickName
	pUser.AccessToken = fetchUser.AccessToken
	pUser.ExpiresAt = fetchUser.ExpiresAt
	pUser.IDToken = fetchUser.IDToken
	pUser.RefreshToken = fetchUser.RefreshToken
	pUser.RawData = fetchUser.RawData

	switch {
	case len(pUser.AccessToken) < 1:
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> pUser.AccessToken", pUser.AccessToken)
		return enc.NewErrNCode(bcnmafiacommon.E001400007, errors.New(bcnmafiacommon.E001400007Msg))
	case len(pUser.UserID) < 1:
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> pUser.UserID", pUser.AccessToken)
		return enc.NewErrNCode(bcnmafiacommon.E001400008, errors.New(bcnmafiacommon.E001400008Msg))
	case len(pUser.Email) < 1:
		utility.PrintLog(bcncommon.SystemLogError, "takeSocialToken() --> pUser.Email", pUser.AccessToken)
		return enc.NewErrNCode(bcnmafiacommon.E001400009, errors.New(bcnmafiacommon.E001400009Msg))
	}

	return enc
}

// getMmbInfoAndSocialGearInfo 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Summary : pMmbRegId로 조회
// @Description : 회원등록아이디로 회원정보 및 소셜연동정보 조회
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoAndSocialGearInfo(db *gorm.DB, err error, pMmbRegId string, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo) (enc *bmlmafiacommon.ErrNCode) {
	// 등록된 사용자 정보 조회
	err = db.Model(&pMmbInfo).Where("mmb_reg_id = ?", pMmbRegId).Limit(1).Find(&pMmbInfo).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getMmbInfoAndSocialGearInfo() --> pMmbInfo", pMmbInfo, "pMmbRegId", pMmbRegId)
		return enc.NewErrNCode(bcnmafiacommon.E000400001, errors.New(bcnmafiacommon.E000400001Msg))
	}
	// 등록된 사용자의 소셜연동정보 조회
	err = db.Model(&pMsgi).Where("mmb_reg_id = ?", pMmbRegId).Limit(1).Find(&pMsgi).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getMmbInfoAndSocialGearInfo() --> pMsgi", pMsgi, "pMmbRegId", pMmbRegId)
		return enc.NewErrNCode(bcnmafiacommon.E000400002, errors.New(bcnmafiacommon.E000400002Msg))
	}
	return enc
}

// getMmbInfoNSocial
// @Summary : 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
// @Description : 회원탈퇴된 회원은 필터링하여 조회함.
// @Param db *gorm.DB, err error, mmbRegId string, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func getMmbInfoNSocial(db *gorm.DB, pEmail string, pProvider string, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo, pMmbInfoNSocial *bmlmafiamem.MmbInfoNSocial) (enc *bmlmafiacommon.ErrNCode) {
	var err error
	err = db.Select(`mi.mmb_reg_id, mi.mmb_st_cd, mi.mmb_no, mi.nick, mi.st_msg, mi.korn_nm, mi.eng_nm, mi.birthdt, mi.gndr_cd, mi.eml
				, mi.cphone_cnty_no, mi.cphone_no, mi.ci, mi.pin_no, mi.mmb_grd_cd, mi.prof_nft_crd_reg_id, mi.act_info_rlse_yn, mi.sys_noti_notc_yn
				, mi.stk_notc_yn, mi.ntrydt, mi.wtddt, mi.inactdt, mi.moddt, mi.modifr, pMsgi.mmb_soc_cert_cd, pMsgi.regdt, pMsgi.soc_gear_ky`).
		Table(`(select * from mmb_info where eml = ?) mi`, pEmail).
		Joins(`inner join (select * from mmb_soc_gear_info where mmb_soc_cert_cd = ?) pMsgi
				on pMsgi.mmb_reg_id = mi.mmb_reg_id`, pProvider). // 소셜연동키(이메일), 회원 소셜 인증 코드(공급자)
		Limit(1).Find(&pMmbInfoNSocial).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "getMmbInfoNSocial --> user.Email %s, pProvider %s", pEmail, pProvider)
		utility.PrintLog(bcncommon.SystemLogError, "getMmbInfoNSocial() --> err", err.Error())
		return enc.NewErrNCode(bcnmafiacommon.E000400003, errors.New(bcnmafiacommon.E000400003Msg))
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMmbInfoNSocial %+v", pMmbInfoNSocial)

	pMmbInfo.MmbRegId = pMmbInfoNSocial.MmbRegId
	pMmbInfo.MmbStCd = pMmbInfoNSocial.MmbStCd
	pMmbInfo.MmbNo = pMmbInfoNSocial.MmbNo
	pMmbInfo.Nick = pMmbInfoNSocial.Nick
	pMmbInfo.StMsg = pMmbInfoNSocial.StMsg
	pMmbInfo.KornNm = pMmbInfoNSocial.KornNm
	pMmbInfo.EngNm = pMmbInfoNSocial.EngNm
	pMmbInfo.Birthdt = pMmbInfoNSocial.Birthdt
	pMmbInfo.GndrCd = pMmbInfoNSocial.GndrCd
	pMmbInfo.Eml = pMmbInfoNSocial.Eml
	pMmbInfo.CphoneCntyNo = pMmbInfoNSocial.CphoneCntyNo
	pMmbInfo.CphoneNo = pMmbInfoNSocial.CphoneNo
	pMmbInfo.Ci = pMmbInfoNSocial.Ci
	pMmbInfo.PinNo = pMmbInfoNSocial.PinNo
	pMmbInfo.MmbGrdCd = pMmbInfoNSocial.MmbGrdCd
	pMmbInfo.ProfNftCrdRegId = pMmbInfoNSocial.ProfNftCrdRegId
	pMmbInfo.ActInfoRlseYn = pMmbInfoNSocial.ActInfoRlseYn
	pMmbInfo.SysNotiNotcYn = pMmbInfoNSocial.SysNotiNotcYn
	pMmbInfo.StkNotcYn = pMmbInfoNSocial.StkNotcYn
	pMmbInfo.Ntrydt = pMmbInfoNSocial.Ntrydt
	pMmbInfo.Wtddt = pMmbInfoNSocial.Wtddt
	pMmbInfo.Inactdt = pMmbInfoNSocial.Inactdt
	pMmbInfo.Moddt = pMmbInfoNSocial.Moddt
	pMmbInfo.Modifr = pMmbInfoNSocial.Modifr

	pMsgi.MmbRegId = pMmbInfoNSocial.MmbRegId
	pMsgi.MmbSocCertCd = pMmbInfoNSocial.MmbSocCertCd
	pMsgi.SocGearKy = pMmbInfoNSocial.SocGearKy
	pMsgi.Regdt = pMmbInfoNSocial.Regdt
	pMsgi.Moddt = pMmbInfoNSocial.Moddt

	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMmbInfo %+v", *pMmbInfo)
	utility.PrintLog(bcncommon.SystemLogDebug, "getMmbInfoNSocial > pMsgi %+v", *pMsgi)

	return enc
}

// deleteAndMakeAppSessionToken 앱세션정보를 레디스에서 삭제 후 재등록
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
// @Param c *gin.Context, db *gorm.DB, rClient *utility.RedisClient, err error, pTknType string, pTokenInfo bmlmafiacommon.WebAppTokenInfo, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return token string, error
func deleteAndMakeAppSessionToken(pTokenKey string, db *gorm.DB, rClient *utility.RedisClient, err error, pTknType string,
	pTokenInfo bmlmafiacommon.WebAppTokenInfo, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo) (encToken string, enc *bmlmafiacommon.ErrNCode) {
	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// 해당 키가 없더라도 무관할 것으로 생각됨. 있다면 삭제하고 없다고 해도 오류를 클라이언트까지 응답을 반환하지 않아도 됨.
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "deleteAndMakeAppSessionToken --> Error to delete redis appToken", err.Error())
		return encToken, enc.NewErrNCode(bcnmafiacommon.E000400004, errors.New(bcnmafiacommon.E000400004Msg))
	}

	newWebAppTokenInfo := bmlmafiacommon.WebAppTokenInfo{
		TokenType:         pTknType,                  // pTknType(토큰타입), --> Public(b) : 최초 접속,  Private(p) : 로그인, Security(s) : 보안 적용
		TokenCntnDvCd:     pTokenInfo.TokenCntnDvCd,  // pCntnDvCd(접속구분코드)
		TokenMmbSocCertCd: pMsgi.MmbSocCertCd,        // 소셜인증코드
		TokenMmbNo:        pMmbInfo.MmbNo,            // pMmbNo(회원번호)
		TokenMmbRegID:     pMmbInfo.MmbRegId,         // pMmbRegID(회원등록ID)
		TokenMmbStCd:      pMmbInfo.MmbStCd,          // 회원상태코드
		TokenMmbCntnIP:    pTokenInfo.TokenMmbCntnIP, // pMmbCntnIP(회원접속IP)
		TokenUDID:         pTokenInfo.TokenUDID,      // pUDID(앱UDID)
		TokenTimeStamp:    pTokenInfo.TokenTimeStamp,
		TokenTimeGap:      pTokenInfo.TokenTimeGap,
	}
	utility.PrintLog(bcncommon.SystemLogDebug, `newWebAppTokenInfo TokenType=%s TokenCntnDvCd=%s TokenMmbSocCertCd=%s TokenMmbSocCertCd=%s TokenMmbNo=%s
		TokenMmbRegID=%s TokenMmbStCd=%s TokenMmbCntnIP=%s TokenUDID=%s TokenTimeStamp=%s TokenTimeGap=%s`,
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbStCd,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
		newWebAppTokenInfo.TokenTimeStamp,
		newWebAppTokenInfo.TokenTimeGap,
	)

	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	token, encToken, resultVal, errCd, errMsg := utility.MakeToken(db,
		newWebAppTokenInfo.TokenType,
		newWebAppTokenInfo.TokenCntnDvCd,
		newWebAppTokenInfo.TokenMmbSocCertCd,
		newWebAppTokenInfo.TokenMmbNo,
		newWebAppTokenInfo.TokenMmbRegID,
		newWebAppTokenInfo.TokenMmbCntnIP,
		newWebAppTokenInfo.TokenUDID,
	)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->token", token)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->tokenVal", encToken)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->resultVal", resultVal)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errCd", errCd)
	utility.PrintLog(bcncommon.SystemLogInfo, "IssTkn-->errMsg", errMsg)

	// 토큰 저장
	if rClient == nil {
		rClient = utility.RedisInit()
	}
	newRedisTokenInfo := bmlmafiacommon.RedisTokenInfo{
		TokenInfo:       token,
		RsaPrivateKey:   "",
		RsaPublicKey:    "",
		AppRsaPublicKey: "",
		SessionAesKey:   "",
	}
	err = rClient.SetKey(encToken, &newRedisTokenInfo, 0) //time.Minute*1
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "deleteAndMakeAppSessionToken --> Error to set redis appToken", err.Error())
		return encToken, enc.NewErrNCode(bcnmafiacommon.E000400005, errors.New(bcnmafiacommon.E000400005Msg))
	}

	return encToken, enc
}

// saveMmbLgnHist 회원가입/로그인시 로그인 히스토리 저장
// @Summary :
// @Description : 앱세션토큰을 갱신하고 갱신한 앱세션토큰을 반환
// @Param tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, srvrTime time.Time, mmbInfo *dbmlmafiamem.MmbInfo, msgi *dbmlmafiamem.MmbSocGearInfo
// @Return error
func saveMmbLgnHist(tx *gorm.DB, err error, pTokenInfo bmlmafiacommon.WebAppTokenInfo, pSrvrTime time.Time, pMmbInfo *dbmlmafiamem.MmbInfo,
	pMsgi *dbmlmafiamem.MmbSocGearInfo) (enc *bmlmafiacommon.ErrNCode) {
	// 로그인 이력 갱신 - 성공이든 실패든 모두 기록
	mmbLgnHist := dbmlmafiamem.MmbLgnHist{
		MmbRegId:     pMmbInfo.MmbRegId,
		LgnDtm:       pSrvrTime,
		MmbSocCertCd: pMsgi.MmbSocCertCd,
		LgnStCd:      stLoginSocial["Y"],
		LgnIp:        pTokenInfo.TokenMmbCntnIP,
	}
	switch {
	case len(mmbLgnHist.MmbRegId) < 1:
		return enc.NewErrNCode(bcnmafiacommon.E000400006, errors.New(bcnmafiacommon.E000400006Msg))
	case len(mmbLgnHist.MmbSocCertCd) < 1:
		return enc.NewErrNCode(bcnmafiacommon.E000400007, errors.New(bcnmafiacommon.E000400007Msg))
	case len(mmbLgnHist.LgnStCd) < 1:
		return enc.NewErrNCode(bcnmafiacommon.E000400008, errors.New(bcnmafiacommon.E000400008Msg))
	case len(mmbLgnHist.LgnIp) < 1:
		return enc.NewErrNCode(bcnmafiacommon.E000400009, errors.New(bcnmafiacommon.E000400009Msg))
	}
	utility.PrintLog(bcncommon.SystemLogDebug, "reg id = %s, st cd = %s", mmbLgnHist.MmbRegId, mmbLgnHist.LgnStCd)
	tx1 := tx.Model(&mmbLgnHist).Create(&mmbLgnHist)
	err = tx1.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "saveMmbLgnHist --> mmbLgnHist err", err.Error())
		return enc.NewErrNCode(bcnmafiacommon.E000400010, errors.New(bcnmafiacommon.E000400010Msg))
	}
	if tx1.RowsAffected < 1 {
		return enc.NewErrNCode(bcnmafiacommon.E000400011, errors.New(bcnmafiacommon.E000400011Msg))
	}
	return enc
}

// checkSignUpProcessStep 회원가입 단계 수행 중 회원정보를 조회하여 회원상태보다 이전 이전단계를 요청했을 때 예외처리
// @Summary :
// @Description : nowStep 기수행 조건임 - 이 단계를 완료해야지만 진행할 수 있으므로 이 단계가 아닌 경우 예외처리됨.
// @Param db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func checkSignUpProcessStep(db *gorm.DB, pMmbStCd string, pConditionStep bcnmafiamem.Status, pWithdrawalDt time.Time) (enc *bmlmafiacommon.ErrNCode) {
	utility.PrintLog(bcncommon.SystemLogDebug, "checkSignUpProcessStep", pMmbStCd)
	switch pMmbStCd {
	case string(bcnmafiamem.Memberstatestop): // 회원상태정지
		return enc.NewErrNCode(bcnmafiacommon.E000400012, errors.New(bcnmafiacommon.E000400012Msg))
	case string(bcnmafiamem.Memberstatewithddt): // 회원상태탈퇴
		// 탈퇴 후 7일 경과되지 않은 회원의 경우에만 안내
		if !nowIsAfterDays(db, pWithdrawalDt, 7) {
			return enc.NewErrNCode(bcnmafiacommon.E000400013, errors.New(bcnmafiacommon.E000400013Msg))
		}
	case string(bcnmafiamem.Memberstateinatvt): // 회원상태휴면
		return enc.NewErrNCode(bcnmafiacommon.E000400014, errors.New(bcnmafiacommon.E000400014Msg))
	default:
		if !(pMmbStCd == string(pConditionStep)) {
			switch bcnmafiamem.Status(pMmbStCd) {
			case bcnmafiamem.Nothing: // 비회원
				// 비회원이면 단계 확인 필요 없음
			case bcnmafiamem.Socialcertfccompl: // 소셜인증완료
				return enc.NewErrNCode(bcnmafiacommon.E000400015, errors.New(bcnmafiacommon.E000400015Msg))
			case bcnmafiamem.Otpcertfccompl: // OTP인증완료
				return enc.NewErrNCode(bcnmafiacommon.E000400017, errors.New(bcnmafiacommon.E000400017Msg))
			case bcnmafiamem.Concernsphereregcompl: // 관심분야등록완료
				return enc.NewErrNCode(bcnmafiacommon.E000400016, errors.New(bcnmafiacommon.E000400016Msg))
			case bcnmafiamem.Nicknameregcompl: // 닉네임등록완료
				return enc.NewErrNCode(bcnmafiacommon.E000400043, errors.New(bcnmafiacommon.E000400043Msg))
			case bcnmafiamem.Pinnumbersettupcompl: // 핀번호설정완료(회원등록완료)
			}
		}
	}
	return enc
}

// checkSetpAndGetMmbInfoAndGetSocialGearInfo 회원정보와 소셜연동정보를 조회하여 가입 단계를 체크
// @Summary :
// @Description : 회원상태코드를 확인하여 프로세스에 맞는 단계가 맞는지 확인
// @Param db *gorm.DB, mmbStCd string, conditionStep bcnmafiamem.Status, withdrawalDt time.Time
// @Return error
func checkSetpAndGetMmbInfoAndGetSocialGearInfo(db *gorm.DB, err error, pMmbInfo *dbmlmafiamem.MmbInfo, pMsgi *dbmlmafiamem.MmbSocGearInfo,
	pConditionStep bcnmafiamem.Status) (enc *bmlmafiacommon.ErrNCode) {
	// 회원정보와 소셜연동정보를 조회
	enc = getMmbInfoAndSocialGearInfo(db, err, pMmbInfo.MmbRegId, pMmbInfo, pMsgi)
	if enc != nil {
		return enc
	}
	// 가입 단계를 체크
	enc = checkSignUpProcessStep(db, pMmbInfo.MmbStCd, pConditionStep, pMmbInfo.Wtddt)
	return enc
}

// nowIsAfterDays 현재 시간이 targetT 시간보다 rangeDt 날짜만큼 이후인지 확인
// @Summary :
// @Description :
// @Param db *gorm.DB, targetT time.Time, rangeDt int
// @Return bool
func nowIsAfterDays(db *gorm.DB, targetT time.Time, pDuration int) bool {
	var rtlBool bool = false

	destDt := targetT.AddDate(0, 0, +pDuration)
	// DB 시간 조회
	srvrTime, _ := utility.GetSrvrTime(db)

	if srvrTime.After(destDt) {
		rtlBool = true
	}
	return rtlBool
}

// MmbStplList MEM-01-001 회원 약관 목록 조회
// @Summary :
// @Description :
// @Param db *gorm.DB
// @Return bmlmafiamem.MmbStplListReply, bool, string, string
func MmbStplList(db *gorm.DB) (bmlmafiamem.MmbStplListReply, bool, string, string) {
	var (
		dbmlStplInfos []dbmlmafiamem.StplInfo
		membersTips   []bmlmafiamem.MmbStp
		reply         bmlmafiamem.MmbStplListReply
		err           error
		enc           *bmlmafiacommon.ErrNCode
	)

	// 약관 목록 조회
	err = db.Find(&dbmlStplInfos, &dbmlStplInfos).Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "MmbStplList --> err", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400010, errors.New(bcnmafiacommon.E000400010Msg))
		return reply, false, enc.Code(), err.Error()
	}

	for _, val := range dbmlStplInfos {
		membersTips = append(membersTips, bmlmafiamem.MmbStp{
			StplNo:      val.StplNo,
			StplNm:      val.StplOffrCd,
			MdtyYn:      val.MdtyYn,
			StplOffrCd:  val.StplOffrCd,
			StplCtt:     val.StplCtt,
			StplFileUrl: val.StplFileLogicPath,
		})
	}
	reply.StplList = membersTips
	utility.PrintLog(bcncommon.SystemLogDebug, "MmbStplList > reply %+v", reply)

	return reply, true, "", ""
}

// SocCert MEM-02-001 소셜 인증 요청
// @Summary :
// @Description : 클라이언트로부터 받은 소셜키와 인증코드로 소셜측으로부터 엑세스토큰을 받은 후 소셜측으로부터 회원정보를 조회하여 그 정보들과 함께 마피아서비스에 회원을 등록하고 앱세션토큰을 발행하여 반환
// @Param c *gin.Context, db *gorm.DB, pSocCertInfo *bmlmafiamem.SocCertReq
// @Return bmlmafiamem.SocCertReply, bool, string, string
// 개발단계이므로 소셜 로그인을 생략하도록 아래 파라미터들을 요청 파라미터에 추가하여 테스트한다.
//"social_user_id": "1",
//"social_user_eml": "test3@gmail.com",
//"social_acs_tkn": "qwert12345",
//"social_prvd": "kakao"
//"social_fake": "Y"
func SocCert(pTokenKey string, pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo,
	db *gorm.DB, pRequest *bmlmafiamem.SocCertReq) (bmlmafiamem.SocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string
		//user      goth.User // 소셜 인증 후 사용자 조회한 결과값
		srvrTime time.Time
		tx       *gorm.DB
		crdValid *gorm.DB

		reply          bmlmafiamem.SocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		comCdInfo dbmlcommon.ComCdInfo
		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		mmbDvic   dbmlmafiamem.MmbDvic

		rClient utility.RedisClient
		enc     *bmlmafiacommon.ErrNCode
		err     error

		//user goth.User
		user User
	)

	// 토큰타입을 기본적으로 b토큰이지만, 등록된 회원이라면 p토큰이어야 함.
	tokenType = bcnmafiamem.TokenTypeB

	// -------------3-1. 앱세션토큰을 검사 - 컨트롤러에서 이미 수행함
	// -------------3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
	// -------------3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
	//enc = takeSocialToken(pHttpReqNRes, &user, pRequest)
	//if enc != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> takeSocialToken", enc.Error())
	//	return reply, false, enc.Code(), enc.Error()
	//}
	enc = user.GetSocFetchUsr(pRequest)
	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr user.UserID", user.UserID)
	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr user.Email", user.Email)
	if len(user.UserID) < 1 || len(user.Email) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr", enc.Error())
		return reply, false, bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Msg
	}

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	enc = getMmbInfoNSocial(db, user.Email, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 이미 회원인 경우
	if len(mmbInfo.MmbRegId) > 0 {
		// 탈퇴 회원이 재가입할 수 있도록 하기 위해 임의로 회원의 가입상태코드를 초기화 함. 단, DB와 동기화 하지 않고, 새로 요청파라미터로 받은 값으로 신규 등록(insert)함.
		// 회원 상태 에 따른 에러 응답시 정상 가입할 수 있도록 미리 상태 변경
		if mmbInfo.MmbStCd == string(bcnmafiamem.Memberstatewithddt) {
			if nowIsAfterDays(db, mmbInfo.Wtddt, 7) {
				mmbInfo.MmbStCd = string(bcnmafiamem.Nothing)
			}
		}

		// 회원 상태에 따른 에러 메시지
		enc = checkSignUpProcessStep(db, mmbInfo.MmbStCd, bcnmafiamem.Nothing, mmbInfo.Wtddt)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> checkSignUpProcessStep", enc.Error())

			// 반환할 회원 상태에 따른 메시지
			rtnEnc := enc

			// TODO 다음 절차를 진행할 수 있도록 에러가 아닌 정상응답으로 토큰과 상태코드를 반환

			// 상태코드 메시지
			err = db.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Limit(1).Find(&comCdInfo).Error
			if err != nil {
				db.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> Limit(1).Find(&comCdInfo)", err.Error(), "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
				enc = enc.NewErrNCode(bcnmafiacommon.E000400025, errors.New(bcnmafiacommon.E000400025Msg))
				return reply, false, enc.Code(), enc.Error()
			}

			// -------------3-8. [Redis] 기존 앱세션토큰 삭제
			// -------------3-9. [Redis] 앱세션토큰 저장
			sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
			if enc != nil {
				db.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
				return reply, false, enc.Code(), enc.Error()
			}

			reply.SessTkn = sessTkn
			reply.MmbStCd = mmbInfo.MmbStCd
			reply.MmbNtryStMsg = comCdInfo.RefnValue1

			return reply, true, rtnEnc.Code(), rtnEnc.Error()
		}
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	utility.PrintLog(bcncommon.SystemLogDebug, "서버 시간", srvrTime)

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, "", err.Error()
	}

	// 회원정보가 없거나 회원정보가 있지만, 탈퇴된지 7일 이상이면 신규생성(탈퇴 회원은 신규로 회원등록아이디를 재발급함.기존 회원등록아이디는 사용하지 않음)
	switch mmbInfo.MmbStCd {
	case string(bcnmafiamem.Nothing):

		// -------------3-6. 회원 등록절차
		// -------------3-6-1. [DB] 회원등록 - 회원 정보 저장(*회원등록ID, *회원상태코드 :  MB00500001, *회원번호, 한글성명, 생년월일, 성별코드, 이메일)
		// 회원정보
		mmbInfo.InitMmbInfo()
		mmbInfo.MmbRegId = utility.MakeBizID("M", 5)
		mmbInfo.MmbStCd = string(bcnmafiamem.Socialcertfccompl) // 소셜인증완료
		mmbInfo.MmbNo = utility.MakeBizNumber("M", 19)
		mmbInfo.Nick = user.NickName
		mmbInfo.KornNm = user.Name
		mmbInfo.Eml = user.Email
		mmbInfo.MmbGrdCd = bcnmafiamem.MmbGrdCommon
		mmbInfo.ActInfoRlseYn = bcnmafiacart.FlagY
		mmbInfo.SysNotiNotcYn = bcnmafiacart.FlagY
		mmbInfo.StkNotcYn = bcnmafiacart.FlagY
		mmbInfo.Ntrydt = srvrTime

		crdValid = tx.Model(&mmbInfo).Select("mmb_reg_id", "mmb_st_cd", "mmb_no", "nick", "korn_nm", "eml", "mmb_grd_cd", "act_info_rlse_yn",
			"sys_noti_notc_yn", "stk_notc_yn", "ntrydt").Create(&mmbInfo)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> Create(&mmbInfo)", err.Error(), "mmbInfo.MmbRegId", mmbInfo.MmbRegId, "mmbInfo.MmbNo", mmbInfo.MmbNo)
			enc = enc.NewErrNCode(bcnmafiacommon.E000400018, errors.New(bcnmafiacommon.E000400018Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode(bcnmafiacommon.E000400019, errors.New(bcnmafiacommon.E000400019Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		crdValid = nil

		// -------------3-6-2. [DB] 회원소셜정보등록 - 회원 소셜 연동 정보 저장(회원등록ID, 회원소셜인증코드 : MB00400001, 소셜연동키)
		// 회원소셜연동정보
		msgi.MmbRegId = mmbInfo.MmbRegId
		msgi.MmbSocCertCd = providerLoginDvCd[user.Provider]
		// 소셜연동키 = 사용자 이메일 주소
		//msgi.SocGearKy = user.Email
		msgi.SocGearKy = user.UserID
		msgi.Regdt = srvrTime

		crdValid = tx.Create(&msgi)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			enc = enc.NewErrNCode(bcnmafiacommon.E000400020, errors.New(bcnmafiacommon.E000400020Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> Create(&msgi)", err.Error(), "msgi.MmbRegId", msgi.MmbRegId, "msgi.MmbSocCertCd", msgi.MmbSocCertCd,
				"msgi.SocGearKy", msgi.SocGearKy)
			enc = enc.NewErrNCode(bcnmafiacommon.E000400021, errors.New(bcnmafiacommon.E000400021Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		crdValid = nil

		// -------------3-6-3. [DB] 디바이스정보등록 또는 수정 - 디바이스 정보 저장(세션토큰->UDID, 회원등록ID)
		// 디바이스 테이블에 현재 앱세션의 디바이스를 조회 - 여러개일 수 있는데 첫번째 것으로 조회
		err = tx.Table(`(select * from mmb_dvic where udid = ?) mmb_dvic`, pWebAppTokenInfo.TokenUDID).Limit(1).Find(&mmbDvic).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> Limit(1).Find(&mmbDvic)", err.Error(), "pWebAppTokenInfo.TokenUDID", pWebAppTokenInfo.TokenUDID)
			enc = enc.NewErrNCode(bcnmafiacommon.E000400022, errors.New(bcnmafiacommon.E000400022Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		utility.PrintLog(bcncommon.SystemLogDebug, "select mmbDvic %+v, ~ udid %s", mmbDvic, pWebAppTokenInfo.TokenUDID)

		// 회원 디바이스 정보
		mmbDvic.MmbRegId = mmbInfo.MmbRegId
		mmbDvic.Moddt = sql.NullTime{Time: srvrTime}

		// 디바이스 정보 조회 후 없을 시 생성
		crdValid = tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "udid"}},
			DoUpdates: clause.AssignmentColumns([]string{"mmb_reg_id", "moddt"}),
		}).Create(&mmbDvic)
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "SocCert --> Create(&mmbDvic)", err.Error(), "mmbDvic.MmbRegId", mmbDvic.MmbRegId)
			enc = enc.NewErrNCode(bcnmafiacommon.E000400023, errors.New(bcnmafiacommon.E000400023Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			enc = enc.NewErrNCode(bcnmafiacommon.E000400024, errors.New(bcnmafiacommon.E000400024Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		crdValid = nil

	case string(bcnmafiamem.Pinnumbersettupcompl), string(bcnmafiamem.Memberstatestop), string(bcnmafiamem.Memberstatewithddt), string(bcnmafiamem.Memberstateinatvt):
		// 등록된 회원은 p토큰
		tokenType = bcnmafiamem.TokenTypeP
	}

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------3-5-3. 기타 상태 메시지 반환
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> Limit(1).Find(&comCdInfo)", err.Error(), "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400025, errors.New(bcnmafiacommon.E000400025Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------3-6-6. 소셜 엑세스트큰 반환 - 응답(세션토큰(소셜인증세션토큰), 회원상태코드, 회원가입상태메시지)
	utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)

	reply.SessTkn = sessTkn
	reply.MmbStCd = mmbInfo.MmbStCd
	reply.MmbNtryStMsg = comCdInfo.RefnValue1

	return reply, true, "", ""
}

// GoglOtimpKyInq MEM-04-004 Google OTP 키 조회
// @Summary :
// @Description : QR 코드 생성 후 반환
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func GoglOtimpKyInq(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB) (bmlmafiamem.GoglOtimpKyInqReply, bool, string, string) {
	var (
		enc      *bmlmafiacommon.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		key      *otp.Key

		reply   bmlmafiamem.GoglOtimpKyInqReply
		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "totp.Generate", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400041, errors.New(bcnmafiacommon.E000400041Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> key", key.String())
	utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> code", key.Secret())

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 5. key를 해당 사용자의 데이터베이스에 저장
	mmbInfo.GoglOtimpKy = key.Secret()
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Updates(&mmbInfo)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400039, errors.New(bcnmafiacommon.E000400039Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode(bcnmafiacommon.E000400040, errors.New(bcnmafiacommon.E000400040Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// 8. 키 반환
	reply.GoglOtimpKy = key.Secret()

	return reply, true, "", ""
}

// GoglOtimpCert MEM-04-005 Google OTP 인증
// @Summary :
// @Description : 사용자가 인증기로부터 입력한 인증번호를 검증
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func GoglOtimpCert(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pRequest *bmlmafiamem.GoglOtimpCertReq) (bmlmafiamem.GoglOtimpCertReply, bool, string, string) {
	var (
		enc      *bmlmafiacommon.ErrNCode
		err      error
		srvrTime time.Time
		crdValid *gorm.DB
		valid    bool

		reply   bmlmafiamem.GoglOtimpCertReply
		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Nicknameregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	utility.PrintLog(bcncommon.SystemLogError, "pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
	utility.PrintLog(bcncommon.SystemLogError, "mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode(bcnmafiacommon.E000400042, errors.New(bcnmafiacommon.E000400042Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = string(bcnmafiamem.Otpcertfccompl)
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		enc = enc.NewErrNCode(bcnmafiacommon.E000400028, errors.New(bcnmafiacommon.E000400028Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "db.Updates(&mmbInfo)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400029, errors.New(bcnmafiacommon.E000400029Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	return reply, true, "", ""
}

// CncrnSphrSave MEM-04-001 관심분야 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pCncrnSphrSave *bmlmafiamem.CncrnSphrSaveReq
// @Return bmlmafiamem.CncrnSphrSaveReply, bool, string, string
func CncrnSphrSave(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.CncrnSphrSaveReq) (bmlmafiamem.CncrnSphrSaveReply, bool, string, string) {

	var (
		enc      *bmlmafiacommon.ErrNCode
		err      error
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply bmlmafiamem.CncrnSphrSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Socialcertfccompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphrSave --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 대상회원의 관심분야공통코드목록을 모두를 다시 생성
	for _, v := range pRequest.CncrnSphrCds {
		crdValid = tx.Create(dbmlmafiamem.MmbCncrnSphr{
			MmbRegId:    mmbInfo.MmbRegId,
			CncrnSphrCd: v.CncrnSphrCd,
			Regdt:       srvrTime,
		})
		err = crdValid.Error
		if err != nil {
			tx.Rollback()
			enc = enc.NewErrNCode(bcnmafiacommon.E000400026, errors.New(bcnmafiacommon.E000400026Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		if crdValid.RowsAffected < 1 {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "CncrnSphrSave Create(dbmlmafiamem.MmbCncrnSphr{})", err.Error(),
				"mmbInfo.MmbRegId", mmbInfo.MmbRegId, "v.CncrnSphrCd", v.CncrnSphrCd)
			enc = enc.NewErrNCode(bcnmafiacommon.E000400027, errors.New(bcnmafiacommon.E000400027Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		crdValid = nil
	}

	// 회원상태 변경
	mmbInfo.MmbStCd = string(bcnmafiamem.Concernsphereregcompl)
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		enc = enc.NewErrNCode(bcnmafiacommon.E000400028, errors.New(bcnmafiacommon.E000400028Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphrSave Update(\"mmb_st_cd\", bcnmafiamem.Concernsphereregcompl)", err.Error(),
			"bcnmafiamem.Concernsphereregcompl", bcnmafiamem.Concernsphereregcompl)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400029, errors.New(bcnmafiacommon.E000400029Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "CncrnSphrSave --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	return reply, true, "", ""
}

// NickSave MEM-04-002 닉네임 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pNicknameSave *bmlmafiamem.NickSaveReq
// @Return bmlmafiamem.NickSaveReply, bool, string, string
func NickSave(pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.NickSaveReq) (bmlmafiamem.NickSaveReply, bool, string, string) {

	var (
		enc      *bmlmafiacommon.ErrNCode
		err      error
		tx       *gorm.DB
		crdValid *gorm.DB
		srvrTime time.Time

		reply bmlmafiamem.NickSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
	)

	// 회원 정보 및 소셜연동정보 조회 후 회원가입 단계 확인
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Concernsphereregcompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NickSave --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	mmbInfo.Nick = pRequest.Nick
	mmbInfo.StMsg = pRequest.StMsg
	// 회원상태 변경
	mmbInfo.MmbStCd = string(bcnmafiamem.Nicknameregcompl)
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "NickSave Updates(&mmbInfo)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400030, errors.New(bcnmafiacommon.E000400030Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "NickSave Updates(&mmbInfo)", err.Error(), "mmbInfo.Nick", mmbInfo.Nick, "mmbInfo.StMsg", mmbInfo.StMsg)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400031, errors.New(bcnmafiacommon.E000400031Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "NickSave --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	return reply, true, "", ""
}

// Pin_NoSave MEM-04-003 핀번호 저장 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pPinNumberSave *bmlmafiamem.Pin_NoSaveReq
// @Return bmlmafiamem.Pin_NoSaveReply, bool, string, string
func Pin_NoSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.Pin_NoSaveReq) (bmlmafiamem.Pin_NoSaveReply, bool, string, string) {

	var (
		enc        *bmlmafiacommon.ErrNCode
		err        error
		sessTkn    string
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		reply bmlmafiamem.Pin_NoSaveReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Pin_No", err.Error(), "pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave CnfmPin_No", err.Error(), "pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Compare", "pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400038, errors.New(bcnmafiacommon.E000400038Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------1. 회원조회 및 회원상태 소셜인증 완료인지 확인
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = checkSetpAndGetMmbInfoAndGetSocialGearInfo(db, err, &mmbInfo, &msgi, bcnmafiamem.Otpcertfccompl)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> checkSetpAndGetMmbInfoAndGetSocialGearInfo", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	// -------------3. 핀번호 저장
	crdValid = tx.Model(&mmbInfo).Update("pin_no", pinHashStr)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(\"pin_no\", pinHashStr)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400033, errors.New(bcnmafiacommon.E000400033Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(\"pin_no\", pinHashStr) pinHashStr", pinHashStr)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400034, errors.New(bcnmafiacommon.E000400034Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// -------------4. 회원상태 변경 저장
	mmbInfo.MmbStCd = string(bcnmafiamem.Pinnumbersettupcompl)
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = tx.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		tx.Rollback()
		enc = enc.NewErrNCode(bcnmafiacommon.E000400028, errors.New(bcnmafiacommon.E000400028Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(mmb_st_cd, bcnmafiamem.Pinnumbersettupcompl)", err.Error(),
			"bcnmafiamem.Pinnumbersettupcompl", bcnmafiamem.Pinnumbersettupcompl)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400029, errors.New(bcnmafiacommon.E000400029Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// -------------5. 로그인 이력 저장
	enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogDebug, "Pin_NoSave saveMmbLgnHist", enc.Error(), "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------6. 앱세션토큰 삭제
	// -------------6-1. 앱세션토큰 갱신 및 저장
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> deleteAndMakeAppSessionToken bcnmafiamem.TokenTypeP", bcnmafiamem.TokenTypeP,
			"pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	reply = bmlmafiamem.Pin_NoSaveReply{
		SessTkn: sessTkn,
		MmbNo:   mmbInfo.MmbNo,
	}
	return reply, true, "", ""
}

// LgnSocCert MEM-05-001 로그인 소셜 인증 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginSocialCertfc *bmlmafiamem.LgnSocCertReq
// @Return bmlmafiamem.LgnSocCertReply, bool, string, string
func LgnSocCert(pHttpReqNRes *bmlmafiamem.HttpReqNRes, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, pTokenKey string, db *gorm.DB,
	pRequest *bmlmafiamem.LgnSocCertReq) (bmlmafiamem.LgnSocCertReply, bool, string, string) {
	var (
		err       error
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		//user goth.User // 소셜 인증 후 사용자 조회한 결과값
		user     User
		tx       *gorm.DB
		srvrTime time.Time

		reply          bmlmafiamem.LgnSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
		enc     *bmlmafiacommon.ErrNCode
	)

	tokenType = bcnmafiamem.TokenTypeB

	// TODO : 개발용 소스코드. 서비스 오픈시 삭제 예정
	if strings.Compare(pRequest.SocialFake, bcnmafiacart.FlagY) == 0 {
		tokenType = bcnmafiamem.TokenTypeP

		var (
			crdValid   *gorm.DB
			pinHashStr string
			key        *otp.Key
		)
		enc = getMmbInfoNSocial(db, pRequest.SocialUserEmail, providerLoginDvCd[pRequest.SocialPrvd], &mmbInfo, &msgi, &mmbInfoNSocial)
		if enc != nil {
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> getMmbInfoNSocial", err.Error())
			return reply, false, enc.Code(), enc.Error()
		}

		utility.PrintLog(bcncommon.SystemLogError, "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		utility.PrintLog(bcncommon.SystemLogError, "strings.Compare", strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Pinnumbersettupcompl)))

		if strings.Compare(mmbInfo.MmbStCd, string(bcnmafiamem.Pinnumbersettupcompl)) != 0 {

			// DB 시간 조회
			srvrTime, _ = utility.GetSrvrTime(db)

			// 3. OTP 키 생성
			key, err = totp.Generate(totp.GenerateOpts{
				Issuer:      bcnmafiamem.MafiaDomain,
				AccountName: pRequest.SocialUserEmail,
				Algorithm:   otp.AlgorithmSHA512,
			})
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "totp.Generate", err.Error())
				enc = enc.NewErrNCode(bcnmafiacommon.E000400041, errors.New(bcnmafiacommon.E000400041Msg))
				return reply, false, enc.Code(), enc.Error()
			}
			utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> key", key.String())
			utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> code", key.Secret())

			// 5. key를 해당 사용자의 데이터베이스에 저장
			mmbInfo.GoglOtimpKy = key.Secret()

			mmbInfo.Nick = strings.Split(pRequest.SocialUserEmail, "@")[0]

			utility.PrintLog(bcncommon.SystemLogError, "SocialUserEmail --> Nick", mmbInfo.Nick)

			// -------------2. 핀번호 해시 변환
			pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, "1532")

			// -------------3. 핀번호 저장
			mmbInfo.PinNo = pinHashStr

			// -------------4. 회원상태 변경 저장
			mmbInfo.MmbStCd = string(bcnmafiamem.Pinnumbersettupcompl)
			mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
			mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
			crdValid = db.Updates(&mmbInfo)
			err = crdValid.Error
			if err != nil {
				enc = enc.NewErrNCode(bcnmafiacommon.E000400028, errors.New(bcnmafiacommon.E000400028Msg))
				return reply, false, enc.Code(), enc.Error()
			}
			if crdValid.RowsAffected < 1 {
				utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(mmb_st_cd, bcnmafiamem.Pinnumbersettupcompl)", err.Error(),
					"bcnmafiamem.Pinnumbersettupcompl", bcnmafiamem.Pinnumbersettupcompl)
				enc = enc.NewErrNCode(bcnmafiacommon.E000400029, errors.New(bcnmafiacommon.E000400029Msg))
				return reply, false, enc.Code(), enc.Error()
			}
		}
		crdValid = nil
		mmbInfo.InitMmbInfo()
		msgi.InitMmbSocGearInfo()
		mmbInfoNSocial = bmlmafiamem.MmbInfoNSocial{}
	}

	// -------------3-1. 앱세션토큰을 검사 - 컨트롤러에서 이미 수행함
	// -------------3-2. [마피아 서버 -> 소셜 인증서버] 상태값과 인증코드로 인가 및 엑세스토큰을 요청함. 소셜 인증서버는 엑세스토큰을 반환해 줌
	// -------------3-3. [마피아 서버 -> 소셜 인증서버] 엑세스 토큰으로 소셜 사용자 정보(닉네임, 이메일 등)를 획득
	//enc = takeSocialToken(pHttpReqNRes, &user, pRequest)
	//if enc != nil {
	//	utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> takeSocialToken", enc.Error())
	//	return reply, false, enc.Code(), enc.Error()
	//}
	enc = user.GetSocFetchUsr(pRequest)
	if len(user.UserID) < 1 || len(user.Email) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> GetSocFetchUsr", enc.Error())
		return reply, false, bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Msg
	}
	utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> GetSocFetchUsr user.UserID", user.UserID, "user.Email", user.Email)

	// 소셜 엑세스토큰은 클라이언트로 전달되고, 서버에서는 가지고 있지 않는다.
	// 소셜 로그인시는 인증 절차를 다시 밟아서 엑세스토큰을 새로 발급 받는다.
	// -------------3-4. 엑세스토큰으로 회원정보를 조회 - 소셜인증코드(엑세스토큰), 소셜연동키(소셜회원번호), 회원상태코드(MB00500005) 등
	enc = getMmbInfoNSocial(db, user.Email, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> getMmbInfoNSocial", err.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// 회원인 경우
	if len(mmbInfo.MmbRegId) > 0 {

		// DB 트랜잭션 시작
		tx = db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
			}
		}()

		if err = tx.Error; err != nil {
			utility.PrintLog(bcncommon.SystemLogError, "Error : tx.Error", err.Error())
			enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
			return reply, false, enc.Code(), enc.Error()
		}

		// DB 시간 조회
		srvrTime, _ = utility.GetSrvrTime(db)

		pWebAppTokenInfo.TokenMmbRegID = mmbInfo.MmbRegId

		// -------------3-5. 회원상태코드에 따라 수행
		utility.PrintLog(bcncommon.SystemLogDebug, stMsgMmb[mmbInfo.MmbStCd]+" 회원소셜인증코드(공급자) = %s, 소셜연동키(엑세스코드) = %s",
			msgi.MmbSocCertCd, msgi.SocGearKy)

		// 탈퇴회원의 경우 탈퇴 7일 경과 후 정상 회원으로 복구 처리 후 후처리 필요
		if mmbInfo.MmbStCd == string(bcnmafiamem.Memberstatewithddt) {
			var nowDt, destDt time.Time
			// -------------3-5-1. 회원탈퇴 : 7일 경과 유무 확인. 경과시 가입처리. 미경과시 상태메시지 반환
			// 탈퇴일로부터 7일을 더한 날짜
			destDt, err = time.Parse(time.RFC3339, mmbInfo.Wtddt.AddDate(0, 0, +7).Format("2000-01-01 01:01:01"))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> time.Parse", err.Error(), "mmbInfo.Wtddt", mmbInfo.Wtddt)
				enc = enc.NewErrNCode(bcnmafiacommon.E000400035, errors.New(bcnmafiacommon.E000400035Msg))
				return reply, false, enc.Code(), enc.Error()
			}
			// 현재
			nowDt, err = time.Parse(time.RFC3339, srvrTime.Format("2000-01-01 01:01:01"))
			if err != nil {
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> time.Parse", err.Error(), "srvrTime", srvrTime)
				enc = enc.NewErrNCode(bcnmafiacommon.E000400036, errors.New(bcnmafiacommon.E000400036Msg))
				return reply, false, enc.Code(), enc.Error()
			}
			if nowDt.After(destDt) {
				// 7일 경과이므로 회원 등록 프로세스가 진행될 수 있도록 상태값을 변경
				mmbInfo.MmbStCd = string(bcnmafiamem.Nothing)
			}
		}

		// -------------3-6. [DB] 로그인 이력 저장
		switch mmbInfo.MmbStCd {
		case string(bcnmafiamem.Nothing):
			utility.PrintLog(bcncommon.SystemLogDebug, "회원등록아이디 = %s, 회원등록번호 = %s", mmbInfo.MmbRegId, mmbInfo.MmbNo)
			enc = saveMmbLgnHist(tx, err, pWebAppTokenInfo, srvrTime, &mmbInfo, &msgi)
			if enc != nil {
				tx.Rollback()
				utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert saveMmbLgnHist", enc.Error(), "pWebAppTokenInfo", pWebAppTokenInfo)
				return reply, false, enc.Code(), enc.Error()
			}
		case string(bcnmafiamem.Pinnumbersettupcompl), string(bcnmafiamem.Memberstatestop), string(bcnmafiamem.Memberstateinatvt), string(bcnmafiamem.Memberstatewithddt):
		default:
		}

		// 상태코드 메시지
		err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Limit(1).Find(&comCdInfo).Error
		if err != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> Limit(1).Find(&comCdInfo)", err.Error(), "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
			enc = enc.NewErrNCode(bcnmafiacommon.E000400025, errors.New(bcnmafiacommon.E000400025Msg))
			return reply, false, enc.Code(), enc.Error()
		}
		// -------------3-8. [Redis] 기존 앱세션토큰 삭제
		// -------------3-9. [Redis] 앱세션토큰 저장
		// redis client
		rClient = *utility.RedisInit()
		defer rClient.Close()
		// 핀번호 확인 요청에서 최종 p토큰이 생성됨
		sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
		if enc != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "LgnSocCert --> pWebAppTokenInfo", pWebAppTokenInfo)
			return reply, false, enc.Code(), enc.Error()
		}

		// 트랜잭션 COMMIT and 오류시 Rollback
		txErr := tx.Commit().Error
		if txErr != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> Commit", txErr.Error())
			enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
			return reply, false, enc.Code(), enc.Error()
		}

		// -------------4. 앱세션트큰 반환 - 응답(앱세션토큰, 회원상태코드, 회원가입상태메시지)
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbNtryStMsg", comCdInfo.RefnValue1)
		reply = bmlmafiamem.LgnSocCertReply{
			SessTkn:      sessTkn,
			MmbStCd:      mmbInfo.MmbStCd,
			MmbNtryStMsg: comCdInfo.RefnValue1, // 회원상태메시지 - 반환할 값
		}
	} else {
		enc = enc.NewErrNCode(bcnmafiacommon.E000400037, errors.New(bcnmafiacommon.E000400037Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	return reply, true, "", ""
}

// LgnPin_NoCnfm MEM-05-002 로그인 핀번호 확인 요청
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func LgnPin_NoCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB,
	pRequest *bmlmafiamem.LgnPin_NoCnfmReq) (bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string) {
	var (
		enc        *bmlmafiacommon.ErrNCode
		err        error
		sessTkn    string // 반환할 세션 토큰
		pinHashStr string

		tx *gorm.DB

		reply bmlmafiamem.LgnPin_NoCnfmReply

		mmbInfo   dbmlmafiamem.MmbInfo
		msgi      dbmlmafiamem.MmbSocGearInfo
		comCdInfo dbmlcommon.ComCdInfo

		rClient utility.RedisClient
	)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Updates(&mmbInfo)", err.Error(), "pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if mmbInfo.PinNo != pinHashStr {
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> MakeHashForSignup mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400038, errors.New(bcnmafiacommon.E000400038Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// DB 트랜잭션 시작
	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	utility.SprintfLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> pTokenKey", pTokenKey, "\npTokenInfo", pWebAppTokenInfo, "\npMmbInfo", &mmbInfo, "\npMsgi", &msgi)

	// -------------3-8. [Redis] 기존 앱세션토큰 삭제
	// -------------3-9. [Redis] 앱세션토큰 저장
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, tx, &rClient, err, bcnmafiamem.TokenTypeP, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> deleteAndMakeAppSessionToken bcnmafiamem.TokenTypeP", bcnmafiamem.TokenTypeP,
			"pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	// 상태코드 메시지
	err = tx.Model(&comCdInfo).Where("com_cd=?", mmbInfo.MmbStCd).Limit(1).Find(&comCdInfo).Error
	if err != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> Limit(1).Find(&comCdInfo)", err.Error(), "mmbInfo.MmbStCd", mmbInfo.MmbStCd)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400025, errors.New(bcnmafiacommon.E000400025Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "LgnPin_NoCnfm --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	reply = bmlmafiamem.LgnPin_NoCnfmReply{
		SessTkn: sessTkn,
		MmbNo:   mmbInfo.MmbNo,
	}
	return reply, true, "", ""
}

// PinNoChgPinCert MEM-17-001 핀번호 변경 소셜 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func PinNoChgPinCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoChgPinCertReq) (bmlmafiamem.PinNoChgSocCertCertReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		pinHashStr string

		reply          bmlmafiamem.PinNoChgSocCertCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial
		socCertReq     *bmlmafiamem.SocCertReq

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *bmlmafiacommon.ErrNCode
		err     error

		//user goth.User
		user User
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 소셜 회원정보 조회
	socCertReq = &bmlmafiamem.SocCertReq{
		MmbSocCertCd:     pRequest.MmbSocCertCd,
		SocCertCd:        pRequest.SocCertCd,
		SocCertStateInfo: "111",
	}
	enc = user.GetSocFetchUsr(socCertReq)
	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr user.UserID", user.UserID)
	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr user.Email", user.Email)
	if len(user.UserID) < 1 || len(user.Email) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr", enc.Error())
		return reply, false, bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Msg
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.Email, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400044, errors.New(bcnmafiacommon.E000400044Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Updates(&mmbInfo)", err.Error(), "pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if mmbInfo.PinNo != pinHashStr {
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> MakeHashForSignup mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400038, errors.New(bcnmafiacommon.E000400038Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoChgSave MEM-17-002 핀번호 변경 저장
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pRequest *bmlmafiamem.PinNoChgSaveReq
// @Return bmlmafiamem.PinNoChgSaveReply, bool, string, string
func PinNoChgSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoChgSaveReq) (bmlmafiamem.PinNoChgSaveReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *bmlmafiacommon.ErrNCode
		err        error
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		rClient utility.RedisClient

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		reply bmlmafiamem.PinNoChgSaveReply
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.ChgPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Pin_No", err.Error(), "pRequest.Pin_No", pRequest.ChgPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.ChgPin_No)

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(\"pin_no\", pinHashStr)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400033, errors.New(bcnmafiacommon.E000400033Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(\"pin_no\", pinHashStr) pinHashStr", pinHashStr)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400034, errors.New(bcnmafiacommon.E000400034Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoChgGoglOtimpCert MEM-17-003 핀 번호 변경 구글 OTP 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func PinNoChgGoglOtimpCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoChgGoglOtimpCertReq) (bmlmafiamem.PinNoChgGoglOtimpCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string
		enc       *bmlmafiacommon.ErrNCode
		err       error
		valid     bool

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.PinNoChgGoglOtimpCertReply

		rClient utility.RedisClient
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	utility.PrintLog(bcncommon.SystemLogError, "pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
	utility.PrintLog(bcncommon.SystemLogError, "mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode(bcnmafiacommon.E000400042, errors.New(bcnmafiacommon.E000400042Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglOtimpChgSocCertCnfm MEM-21-001 구글 OTP 변경 소셜 인증 확인
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgSocCertCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglOtimpChgSocCertCnfmReq) (bmlmafiamem.GoglOtimpChgSocCertCnfmReply, bool, string, string) {

	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		reply          bmlmafiamem.GoglOtimpChgSocCertCnfmReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial
		socCertReq     *bmlmafiamem.SocCertReq

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *bmlmafiacommon.ErrNCode
		err     error

		//user goth.User
		user User
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 소셜 회원정보 조회
	socCertReq = &bmlmafiamem.SocCertReq{
		MmbSocCertCd:     pRequest.MmbSocCertCd,
		SocCertCd:        pRequest.SocCertCd,
		SocCertStateInfo: "1",
	}
	enc = user.GetSocFetchUsr(socCertReq)
	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr user.UserID", user.UserID)
	utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr user.Email", user.Email)
	if len(user.UserID) < 1 || len(user.Email) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr", enc.Error())
		return reply, false, bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Msg
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.Email, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400044, errors.New(bcnmafiacommon.E000400044Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglPtimpChgPinNoCnfm MEM-21-002 구글 OTP 변경 핀번호 확인
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglPtimpChgPinNoCnfm(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglPtimpChgPinNoCnfmReq) (bmlmafiamem.GoglPtimpChgPinNoCnfmReply, bool, string, string) {
	var (
		enc        *bmlmafiacommon.ErrNCode
		err        error
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		pinHashStr string

		reply bmlmafiamem.GoglPtimpChgPinNoCnfmReply

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Updates(&mmbInfo)", err.Error(), "pRequest.Pin_No", pRequest.Pin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	if mmbInfo.PinNo != pinHashStr {
		utility.PrintLog(bcncommon.SystemLogDebug, "LgnPin_NoCnfm --> MakeHashForSignup mmbInfo.PinNo", mmbInfo.PinNo, "pinHashStr", pinHashStr)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400038, errors.New(bcnmafiacommon.E000400038Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// GoglOtimpChgKyInq MEM-21-003 Google OTP 변경 키 조회
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgKyInq(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglOtimpChgKyInqReq) (bmlmafiamem.GoglOtimpChgKyInqReply, bool, string, string) {
	var (
		enc *bmlmafiacommon.ErrNCode
		err error

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.GoglOtimpChgKyInqReply
	)

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	reply.GoglOtimpKy = mmbInfo.GoglOtimpKy

	return reply, true, "", ""
}

// GoglOtimpChgCert MEM-21-004 Google OTP 변경
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, pLoginPinNumberConfirmationReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.LgnPin_NoCnfmReply, bool, string, string
func GoglOtimpChgCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.GoglOtimpChgCertReq) (bmlmafiamem.GoglOtimpChgCertReply, bool, string, string) {
	var (
		enc      *bmlmafiacommon.ErrNCode
		err      error
		valid    bool
		srvrTime time.Time
		crdValid *gorm.DB
		key      *otp.Key

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.GoglOtimpChgCertReply
	)

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	utility.PrintLog(bcncommon.SystemLogError, "pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
	utility.PrintLog(bcncommon.SystemLogError, "mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode(bcnmafiacommon.E000400042, errors.New(bcnmafiacommon.E000400042Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// 3. OTP 키 생성
	key, err = totp.Generate(totp.GenerateOpts{
		Issuer:      bcnmafiamem.MafiaDomain,
		AccountName: mmbInfo.Eml,
		Algorithm:   otp.AlgorithmSHA512,
	})
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "totp.Generate", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400041, errors.New(bcnmafiacommon.E000400041Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> key", key.String())
	utility.PrintLog(bcncommon.SystemLogError, "GoglOtimpKyInq --> code", key.Secret())

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// 5. key를 해당 사용자의 데이터베이스에 저장
	mmbInfo.GoglOtimpKy = key.Secret()
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: pWebAppTokenInfo.TokenMmbRegID, Valid: true}
	crdValid = db.Updates(&mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Updates(&mmbInfo)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400039, errors.New(bcnmafiacommon.E000400039Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		enc = enc.NewErrNCode(bcnmafiacommon.E000400040, errors.New(bcnmafiacommon.E000400040Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// 8. 키 반환
	reply.GoglOtimpKy = key.Secret()

	return reply, true, "", ""
}

// PinNoLostRegSocCert MEM-22-001 핀 번호 분실 등록 소셜 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegSocCertReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.PinNoLostRegSocCertReply, bool, string, string
func PinNoLostRegSocCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoLostRegSocCertReq) (bmlmafiamem.PinNoLostRegSocCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string

		reply          bmlmafiamem.PinNoLostRegSocCertReply
		mmbInfoNSocial bmlmafiamem.MmbInfoNSocial
		socCertReq     *bmlmafiamem.SocCertReq

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		rClient utility.RedisClient
		enc     *bmlmafiacommon.ErrNCode
		err     error

		//user goth.User
		user User
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 소셜 회원정보 조회
	socCertReq = &bmlmafiamem.SocCertReq{
		MmbSocCertCd:     pRequest.MmbSocCertCd,
		SocCertCd:        pRequest.SocCertCd,
		SocCertStateInfo: "111",
	}
	enc = user.GetSocFetchUsr(socCertReq)
	utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegSocCert --> GetSocFetchUsr user.UserID", user.UserID)
	utility.PrintLog(bcncommon.SystemLogError, "PinNoLostRegSocCert --> GetSocFetchUsr user.Email", user.Email)
	if len(user.UserID) < 1 || len(user.Email) < 1 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> GetSocFetchUsr", enc.Error())
		return reply, false, bcnmafiacommon.E000400045, bcnmafiacommon.E000400045Msg
	}

	// 공급자와 이메일로 회원정보(mmbInfo) 및 회원소셜연동(msgi) 정보를 조회
	enc = getMmbInfoNSocial(db, user.Email, providerLoginDvCd[user.Provider], &mmbInfo, &msgi, &mmbInfoNSocial)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> getMmbInfoNSocial", enc.Error())
		return reply, false, enc.Code(), enc.Error()
	}

	// 요청회원번호와 소셜인증한 회원정보를 확인 후 일치하지 않으면 오류
	if strings.Compare(mmbInfo.MmbNo, pRequest.MmbNo) != 0 {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> mmbInfo.MmbNo, pRequest.MmbNo", mmbInfo.MmbNo, pRequest.MmbNo)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400044, errors.New(bcnmafiacommon.E000400044Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostRegGoglOtimpCert MEM-22-002 핀 번호 분실 등록 구글 OTP 인증
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegGoglOtimpCertReq *bmlmafiamem.LgnPin_NoCnfmReq
// @Return bmlmafiamem.PinNoLostRegGoglOtimpCertReply, bool, string, string
func PinNoLostRegGoglOtimpCert(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoLostRegGoglOtimpCertReq) (bmlmafiamem.PinNoLostRegGoglOtimpCertReply, bool, string, string) {
	var (
		sessTkn   string // 반환할 세션 토큰
		tokenType string
		enc       *bmlmafiacommon.ErrNCode
		err       error
		valid     bool

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo
		reply   bmlmafiamem.PinNoLostRegGoglOtimpCertReply

		rClient utility.RedisClient
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	// 1. 디비에 저장된 키를 다시 꺼내옴
	// 2. 패스코드 검증
	utility.PrintLog(bcncommon.SystemLogError, "pRequest.GoglOtimpKy", pRequest.GoglOtimpCertNo)
	utility.PrintLog(bcncommon.SystemLogError, "mmbInfo.GoglOtimpKy", mmbInfo.GoglOtimpKy)
	valid = totp.Validate(pRequest.GoglOtimpCertNo, mmbInfo.GoglOtimpKy)
	if !valid {
		utility.PrintLog(bcncommon.SystemLogError, "OTP Invalid passcode!")
		enc = enc.NewErrNCode(bcnmafiacommon.E000400042, errors.New(bcnmafiacommon.E000400042Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	utility.PrintLog(bcncommon.SystemLogError, "OTP Valid passcode!")

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// PinNoLostSave MEM-22-003 핀번호 분실 저장
// @Summary :
// @Description :
// @Param c *gin.Context, db *gorm.DB, PinNoLostRegGoglOtimpCertReq *bmlmafiamem.PinNoLostSaveReq
// @Return bmlmafiamem.PinNoLostSaveReply, bool, string, string
func PinNoLostSave(pTokenKey string, pWebAppTokenInfo bmlmafiacommon.WebAppTokenInfo, db *gorm.DB, pMmbInfo bmlmafiamem.MmbInfo,
	pRequest *bmlmafiamem.PinNoLostSaveReq) (bmlmafiamem.PinNoLostSaveReply, bool, string, string) {
	var (
		sessTkn    string // 반환할 세션 토큰
		tokenType  string
		enc        *bmlmafiacommon.ErrNCode
		err        error
		pinHashStr string
		srvrTime   time.Time
		tx         *gorm.DB
		crdValid   *gorm.DB

		rClient utility.RedisClient

		mmbInfo dbmlmafiamem.MmbInfo
		msgi    dbmlmafiamem.MmbSocGearInfo

		reply bmlmafiamem.PinNoLostSaveReply
	)

	tokenType = bcnmafiamem.TokenTypeP

	// 회원 정보 및 소셜연동정보 조회
	mmbInfo.MmbRegId = pWebAppTokenInfo.TokenMmbRegID
	enc = getMmbInfoAndSocialGearInfo(db, err, pWebAppTokenInfo.TokenMmbRegID, &mmbInfo, &msgi)
	if enc != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("LgnPin_NoCnfm --> getMmbInfoAndSocialGearInfo"))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.Pin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Pin_No", err.Error(), "pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	if _, err = strconv.ParseInt(pRequest.CnfmPin_No, 10, 64); err != nil {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave CnfmPin_No", err.Error(), "pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400032, errors.New(bcnmafiacommon.E000400032Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// 핀번호 일치 여부 확인
	if strings.Compare(pRequest.Pin_No, pRequest.CnfmPin_No) != 0 {
		utility.SprintfLog(bcncommon.SystemLogError, "Pin_NoSave Compare", "pRequest.Pin_No", pRequest.Pin_No, "pRequest.CnfmPin_No", pRequest.CnfmPin_No)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400038, errors.New(bcnmafiacommon.E000400038Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	tx = db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Error : tx.Error", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499998, errors.New(bcnmafiacommon.E000499998Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	// DB 시간 조회
	srvrTime, _ = utility.GetSrvrTime(db)

	// -------------2. 핀번호 해시 변환
	pinHashStr = utility.MakeHashForSignup(mmbInfo.MmbRegId, pRequest.Pin_No)

	// -------------3. 핀번호 저장
	mmbInfo.PinNo = pinHashStr
	mmbInfo.Moddt = sql.NullTime{Time: srvrTime, Valid: true}
	mmbInfo.Modifr = sql.NullString{String: mmbInfo.MmbRegId, Valid: true}
	crdValid = tx.Model(&mmbInfo).Updates(mmbInfo)
	err = crdValid.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(\"pin_no\", pinHashStr)", err.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000400033, errors.New(bcnmafiacommon.E000400033Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	if crdValid.RowsAffected < 1 {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave Update(\"pin_no\", pinHashStr) pinHashStr", pinHashStr)
		enc = enc.NewErrNCode(bcnmafiacommon.E000400034, errors.New(bcnmafiacommon.E000400034Msg))
		return reply, false, enc.Code(), enc.Error()
	}
	crdValid = nil

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// -------------3-6-4. [Redis] 기존 앱세션토큰 삭제 - 세션 토큰 삭제(redis)
	// -------------3-6-5. [Redis] 앱세션토큰 저장 - 소셜인증세션토큰(엑세스토큰) 저장(redis)
	sessTkn, enc = deleteAndMakeAppSessionToken(pTokenKey, db, &rClient, err, tokenType, pWebAppTokenInfo, &mmbInfo, &msgi)
	if enc != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "SocCert --> deleteAndMakeAppSessionToken tokenType", tokenType, "pWebAppTokenInfo", pWebAppTokenInfo)
		return reply, false, enc.Code(), enc.Error()
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		tx.Rollback()
		utility.PrintLog(bcncommon.SystemLogError, "Pin_NoSave --> Commit", txErr.Error())
		enc = enc.NewErrNCode(bcnmafiacommon.E000499999, errors.New(bcnmafiacommon.E000499999Msg))
		return reply, false, enc.Code(), enc.Error()
	}

	reply.SessTkn = sessTkn

	return reply, true, "", ""
}

// SocLgoutWithDelAppSessTkn 소셜 로그아웃 및 앱세션토큰 삭제
// @Summary :
// @Description : 플랫폼 로그아웃/탈퇴시 소셜도 함께 로그아웃. 소셜 로그아웃을 했다는 것은 플랫폼을 다시 이용하기 위해서는 소셜로그인이 반드시 필요하기 때문에 앱세션토큰을 삭제하여 플랫폼 로그인을 유도하기 위함.
// @Param pTokenKey string, c *gin.Context
// @Return error
func SocLgoutWithDelAppSessTkn(pTokenKey string, pHttp bmlmafiamem.HttpReqNRes) error {
	var (
		err     error
		rClient utility.RedisClient
	)

	// 소셜 로그아웃
	err = gothic.Logout(pHttp.Res, pHttp.Req)

	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 앱세션토큰삭제 레디스
	err = rClient.DelKey(pTokenKey)
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
	}

	return err
}

// DelMbrReq : member hard delete
// @Summary : 회원삭제시 DB delete
// @Description :
// @Param db *gorm.DB, pDelMbrInfoReq *bmlmafiamem.DelMbrInfoReq
// @Return gin.H
func DelMbrReq(db *gorm.DB, pRequest *bmlmafiamem.DelMbrInfoReq) (bmlmafiamem.MmbInfoForDel, bool, string, string) {
	var (
		err            error
		mmbInfoForDels []bmlmafiamem.MmbInfoForDel
		mmbInfo        dbmlmafiamem.MmbInfo
		msgi           dbmlmafiamem.MmbSocGearInfo
		mmbDvic        dbmlmafiamem.MmbDvic
		rClient        utility.RedisClient
		testDb         *gorm.DB
	)
	// redis client
	rClient = *utility.RedisInit()
	defer rClient.Close()

	// 회원조회
	testDb = db.Select(`mmb_info.mmb_reg_id, mmb_info.mmb_st_cd, mmb_info.eml, mmb_soc_gear_info.mmb_soc_cert_cd, mmb_soc_gear_info.soc_gear_ky, mmb_dvic.udid`).Model(&mmbInfo)
	testDb = testDb.Joins(`left join mmb_soc_gear_info ON mmb_soc_gear_info.mmb_reg_id = mmb_info.mmb_reg_id`)
	testDb = testDb.Joins(`left join mmb_dvic ON mmb_dvic.mmb_reg_id = mmb_info.mmb_reg_id`)
	switch {
	case len(pRequest.MmbRegID) > 0 && len(pRequest.SocialUserEmail) < 1 && len(pRequest.SocialPrvd) < 1:
		// 조건1 회원등록아이디로만 삭제
		testDb = testDb.Where("mmb_info.mmb_reg_id=?", pRequest.MmbRegID)
	case len(pRequest.MmbRegID) > 0 && len(pRequest.SocialUserEmail) > 0 && len(pRequest.SocialPrvd) > 0:
		// 조건2 회원등록아이디, 이메일, 소셜공급자로 삭제
		testDb = testDb.Where("mmb_info.mmb_reg_id=? and mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pRequest.MmbRegID, pRequest.SocialUserEmail, providerLoginDvCd[pRequest.SocialPrvd])
	case len(pRequest.MmbRegID) < 1 && len(pRequest.SocialUserEmail) > 0 && len(pRequest.SocialPrvd) < 1:
		// 조건3 이메일로만 삭제
		testDb = testDb.Where("mmb_info.eml=?", pRequest.SocialUserEmail)
	case len(pRequest.MmbRegID) < 1 && len(pRequest.SocialUserEmail) > 0 && len(pRequest.SocialPrvd) > 0:
		// 조건4 이메일, 소셜공급자로만 삭제
		testDb = testDb.Where("mmb_info.eml=? and mmb_soc_gear_info.mmb_soc_cert_cd=?", pRequest.SocialUserEmail, providerLoginDvCd[pRequest.SocialPrvd])
	default:
		utility.PrintLog(bcncommon.SystemLogDebug, "", errors.New("삭제조건 불충분으로 오류 발생"))
		return mmbInfoForDels[0], false, "", err.Error()
	}
	testDb = testDb.Find(&mmbInfoForDels)
	err = testDb.Error
	if err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfoNSocial select", err.Error())
		return mmbInfoForDels[0], false, "", err.Error()
	}
	if testDb.RowsAffected < 1 {
		utility.PrintLog(bcncommon.SystemLogDebug, "mmbInfoNSocial select", "nothing {}")
		return mmbInfoForDels[0], false, "", "회원정보 조회 실패. 회원이 아닙니다."
	}

	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.recover", r)
		}
	}()

	if err = tx.Error; err != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "Error : tx.Error", err.Error())
		return mmbInfoForDels[0], false, "", err.Error()
	}

	for i, v := range mmbInfoForDels {

		if len(v.MmbRegId) > 0 {
			// 사용자의 디바이스 정보가 여러개 일 수 있으므로 모두 삭제
			if len(v.Udid) > 0 {
				mmbDvic.MmbRegId = v.MmbRegId
				mmbDvic.Udid = v.Udid
				// 디바이스정보 삭제
				testDb = tx.Delete(&mmbDvic)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbDvic failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}
			}

			if i == 0 {

				if len(v.MmbSocCertCd) > 0 {
					msgi.MmbRegId = v.MmbRegId
					msgi.MmbSocCertCd = v.MmbSocCertCd
					// 소셜연동정보 삭제
					testDb = tx.Delete(&msgi, &msgi)
					err = testDb.Error
					if err != nil {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
						return mmbInfoForDels[0], false, "", err.Error()
					}
					if testDb.RowsAffected < 1 {
						tx.Rollback()
						utility.PrintLog(bcncommon.SystemLogDebug, "delete msgi failed", err.Error())
						return mmbInfoForDels[0], false, "", err.Error()
					}
				}

				mmbInfo.MmbRegId = v.MmbRegId
				// 회원정보 삭제
				testDb = tx.Delete(&mmbInfo, &mmbInfo)
				err = testDb.Error
				if err != nil {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}
				if testDb.RowsAffected < 1 {
					tx.Rollback()
					utility.PrintLog(bcncommon.SystemLogDebug, "delete mmbInfo failed", err.Error())
					return mmbInfoForDels[0], false, "", err.Error()
				}

				// 앱세션토큰삭제 레디스
				err = rClient.DelKey(v.MmbRegId)
				if err != nil {
					utility.PrintLog(bcncommon.SystemLogDebug, "Error to delete redis appToken", err.Error())
				}
			}
		}
	}

	// 트랜잭션 COMMIT and 오류시 Rollback
	txErr := tx.Commit().Error
	if txErr != nil {
		utility.PrintLog(bcncommon.SystemLogDebug, "CncrnSphrSave Commit", txErr.Error())
		tx.Rollback()
		return mmbInfoForDels[0], false, "", txErr.Error()
	}

	return mmbInfoForDels[0], true, "", ""
}
