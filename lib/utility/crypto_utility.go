package utility

import (
	bcncommon "bcapi/com/bizconst/common"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"html"
	"io"
	"strings"
)

var (
	// ErrInvalidBlockSize indicates hash blocksize <= 0.
	ErrInvalidBlockSize = errors.New("invalid blocksize")

	// ErrInvalidPKCS7Data indicates bad input to PKCS7 pad or unpad.
	ErrInvalidPKCS7Data = errors.New("invalid PKCS7 data (empty or not padded)")

	// ErrInvalidPKCS7Padding indicates PKCS7 unpad fails to bad input.
	ErrInvalidPKCS7Padding = errors.New("invalid padding on input")
)

// MakeHash : Authorized blocks unauthorized requestrs
func MakeHash(val string) string {
	hasher := sha256.New()
	hasher.Size()
	hasher.Write([]byte(val))
	data := hasher.Sum(nil)
	retVal := hex.EncodeToString(data)
	return retVal
}

// PKCS7Padding : blockSize is the size of each packet aes
func PKCS7Padding(plaintext []byte, blockSize int) []byte {
	padding := blockSize - len(plaintext)%blockSize         // padding value is 16 - x
	padText := bytes.Repeat([]byte{byte(padding)}, padding) // bytes to be filled: padding a padding byte value
	return append(plaintext, padText...)                    // fill in behind the plaintext
}

// PKCS7UnPadding :
func PKCS7UnPadding(plaintext []byte) []byte {
	length := len(plaintext)
	unpadding := int(plaintext[length-1]) // read the last byte value
	return plaintext[:length-unpadding]
}

// Ase256cbcEnc :
func Ase256cbcEnc(pText string, pKey string) string {
	bKey := []byte(pKey)
	bPlaintext := []byte(base64.StdEncoding.EncodeToString([]byte(html.EscapeString(pText))))

	block, err := aes.NewCipher(bKey)
	if err != nil {
		return ""
	}

	bPlaintext = PKCS7Padding(bPlaintext, aes.BlockSize)
	ciphertext := make([]byte, len(bPlaintext)+aes.BlockSize)

	iv := ciphertext[:aes.BlockSize]

	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return ""
	}

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], bPlaintext[:])

	return hex.EncodeToString(ciphertext)
}

// Ase256cbcDec :
func Ase256cbcDec(pText string, pkey string) (string, string) {
	bKey := []byte(pkey)
	bPlaintext, err := hex.DecodeString(pText)
	block, err := aes.NewCipher(bKey)
	if err != nil {
		return "", "CM00000002"
	}

	iv := bPlaintext[:aes.BlockSize] // intercept iv
	mode := cipher.NewCBCDecrypter(block, iv)
	bPlaintext = bPlaintext[aes.BlockSize:] // intercepted ciphertext
	mode.CryptBlocks(bPlaintext, bPlaintext)
	bPlaintext = PKCS7UnPadding(bPlaintext)

	fiResultVal, err := base64.StdEncoding.DecodeString(string(bPlaintext))
	if err != nil {
		fmt.Println(err)
		return "", "CM00000002"
	}

	return html.UnescapeString(string(fiResultVal)), ""
}

// comRsaKey : RSA 공개/개인키
type comRsaKey struct {
	publicKey  *rsa.PublicKey
	privateKey *rsa.PrivateKey
}

// RsaGenerateKey : RSA 키 생성
func RsaGenerateKey() (comRsaKey, error) {
	var rKey comRsaKey

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return rKey, err
	}

	rKey.publicKey = &privateKey.PublicKey
	rKey.privateKey = privateKey

	return rKey, nil
}

// PublicKeyToPemString : RSA 공개키 문자열 변환
func (rKey comRsaKey) PublicKeyToPemString() string {
	return string(
		pem.EncodeToMemory(
			&pem.Block{
				Type:  "RSA PUBLIC KEY",
				Bytes: x509.MarshalPKCS1PublicKey(rKey.publicKey),
			},
		),
	)
}

// PrivateKeyToPemString : RSA 개인키 문자열 변환
func (rKey comRsaKey) PrivateKeyToPemString() string {
	return string(
		pem.EncodeToMemory(
			&pem.Block{
				Type:  "RSA PRIVATE KEY",
				Bytes: x509.MarshalPKCS1PrivateKey(rKey.privateKey),
			},
		),
	)
}

func ConvertBytesToPublicKey(keyBytes []byte) (*rsa.PublicKey, error) {
	var err error

	block, _ := pem.Decode(keyBytes)
	blockBytes := block.Bytes
	ok := x509.IsEncryptedPEMBlock(block)

	if ok {
		blockBytes, err = x509.DecryptPEMBlock(block, nil)
		if err != nil {
			return nil, err
		}
	}

	publicKey, err := x509.ParsePKCS1PublicKey(blockBytes)
	if err != nil {
		return nil, err
	}

	return publicKey, nil
}

func CipherToPemString(cipher []byte) string {
	return string(
		pem.EncodeToMemory(
			&pem.Block{
				Type:  "MESSAGE",
				Bytes: cipher,
			},
		),
	)
}

func ConvertBytesToPrivateKey(keyBytes []byte) (*rsa.PrivateKey, error) {
	var err error

	block, _ := pem.Decode(keyBytes)
	blockBytes := block.Bytes
	ok := x509.IsEncryptedPEMBlock(block)

	if ok {
		blockBytes, err = x509.DecryptPEMBlock(block, nil)
		if err != nil {
			return nil, err
		}
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(blockBytes)
	if err != nil {
		return nil, err
	}

	return privateKey, nil
}

func PemStringToCipher(encryptedMessage string) []byte {
	b, _ := pem.Decode([]byte(encryptedMessage))

	return b.Bytes
}

func AESCBCPKCS5Encrypt(src string, key []byte, initialVector string) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "AESCBCPKCS5Encrypt->aes.NewCipher", "key: ", string(key))
		return nil
	}
	if strings.Compare(src, "") == 0 {
		PrintLog(nil, bcncommon.SystemLogError, "AESCBCPKCS5Encrypt->compare src", "plain content empty")
		return nil
	}
	ecb := cipher.NewCBCEncrypter(block, []byte(initialVector))
	content := []byte(src)
	content = PKCS5Padding(content, block.BlockSize())
	crypted := make([]byte, len(content))
	ecb.CryptBlocks(crypted, content)

	return crypted
}

func AESCBCPKCS5Decrypt(crypt []byte, key []byte, initialVector string) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		PrintLog(nil, bcncommon.SystemLogError, "AESCBCPKCS5Encrypt->aes.NewCipher", "key: ", string(key))
		return nil
	}
	if len(crypt) == 0 {
		PrintLog(nil, bcncommon.SystemLogError, "AESCBCPKCS5Encrypt->compare crypt", "plain content empty")
		return nil
	}
	ecb := cipher.NewCBCDecrypter(block, []byte(initialVector))
	decrypted := make([]byte, len(crypt))
	ecb.CryptBlocks(decrypted, crypt)

	return PKCS5Trimming(decrypted)
}

func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

func PKCS5Trimming(encrypt []byte) []byte {
	padding := encrypt[len(encrypt)-1]
	return encrypt[:len(encrypt)-int(padding)]
}

func DeriveKeyAndIv(passphrase []byte, salt []byte) ([]byte, []byte) {
	passSalt := append(passphrase, salt...)

	var di = make([]byte, 0)
	var dx = make([]byte, 0)

	for i := 0; i < 3; i++ {
		md5 := md5.New()
		di = append(di, passSalt...)
		_, err := md5.Write(di)
		if err != nil {
			fmt.Println(err)
		}
		di = md5.Sum(nil)
		dx = append(dx, di...)
	}
	return dx[:32], dx[32:48]
}

// // Ase256gcmEnc :
// func Ase256gcmEnc(plaintext string, key string, iv string, blockSize int) string {
// 	// The key argument should be the AES key, either 16 or 32 bytes
// 	// to select AES-128 or AES-256.
// 	bKey := []byte(key)
// 	bPlaintext := []byte(plaintext)

// 	block, err := aes.NewCipher(bKey)
// 	if err != nil {
// 		panic(err.Error())
// 	}

// 	//nonce := make([]byte, 12)
// 	nonce, _ := hex.DecodeString("bb8ef84243d2ee95a41c6c57")

// 	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
// 		panic(err.Error())
// 	}

// 	aesgcm, err := cipher.NewGCM(block)
// 	if err != nil {
// 		panic(err.Error())
// 	}

// 	ciphertext := aesgcm.Seal(nil, nonce, bPlaintext, nil)

// 	return hex.EncodeToString(ciphertext)
// }

// // Ase256gcmDec :
// func Ase256gcmDec(plaintext string, key string, iv string, blockSize int) string {
// 	// The key argument should be the AES key, either 16 or 32 bytes
// 	// to select AES-128 or AES-256.
// 	bKey := []byte(key)
// 	ciphertext, _ := hex.DecodeString(plaintext)

// 	nonce, _ := hex.DecodeString("bb8ef84243d2ee95a41c6c57")

// 	block, err := aes.NewCipher(bKey)
// 	if err != nil {
// 		panic(err.Error())
// 	}

// 	aesgcm, err := cipher.NewGCM(block)
// 	if err != nil {
// 		panic(err.Error())
// 	}

// 	curtext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
// 	if err != nil {
// 		panic(err.Error())
// 	}

// 	return string(curtext)
// }

// // PKCS5Padding :
// func PKCS5Padding(ciphertext []byte, blockSize int) []byte {
// 	padding := blockSize - len(ciphertext)%blockSize
// 	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
// 	return append(ciphertext, padtext...)
// }

// // PKCS5Trimming :
// func PKCS5Trimming(encrypt []byte) []byte {
// 	padding := encrypt[len(encrypt)-1]
// 	return encrypt[:len(encrypt)-int(padding)]
// }

// // PKCS7Pad :
// func PKCS7Pad(b []byte, blocksize int) ([]byte, error) {
// 	if blocksize <= 0 {
// 		return nil, ErrInvalidBlockSize
// 	}
// 	if b == nil || len(b) == 0 {
// 		return nil, ErrInvalidPKCS7Data
// 	}
// 	n := blocksize - (len(b) % blocksize)
// 	pb := make([]byte, len(b)+n)
// 	copy(pb, b)
// 	copy(pb[len(b):], bytes.Repeat([]byte{byte(n)}, n))
// 	return pb, nil
// }

// // PKCD7Unpad :
// func PKCD7Unpad(b []byte, blocksize int) ([]byte, error) {
// 	if blocksize <= 0 {
// 		return nil, ErrInvalidBlockSize
// 	}
// 	if b == nil || len(b) == 0 {
// 		return nil, ErrInvalidPKCS7Data
// 	}
// 	if len(b)%blocksize != 0 {
// 		return nil, ErrInvalidPKCS7Padding
// 	}
// 	c := b[len(b)-1]
// 	n := int(c)
// 	if n == 0 || n > len(b) {
// 		return nil, ErrInvalidPKCS7Padding
// 	}
// 	for i := 0; i < n; i++ {
// 		if b[len(b)-n+i] != c {
// 			return nil, ErrInvalidPKCS7Padding
// 		}
// 	}
// 	return b[:len(b)-n], nil
// }

// // initialization vector
// var ivString = "a.osheng.win"

//  // AES encryption
// func AesEncrypt(src, key string) string {
//     plaintext := []byte(src)
//     keyByte := md5.Sum([]byte(key))
//     block, err := aes.NewCipher(keyByte[:])
//     if err != nil {
//         panic("invalid decrypt key")
//     }
// 	blockSize := block.BlockSize()
// 	plaintext = PKCS5Padding(plaintext, blockSize)
// 	iv := []byte(ivDefValue)
// 	blockMode := cipher.NewCBCEncrypter(block, iv)

// 	ciphertext := make([]byte, len(plaintext))
// 	blockMode.CryptBlocks(ciphertext, plaintext)

// 	return fmt.Sprintf("%X", ciphertext)
// }

//  // AES decryption
// func AesDecrypt(secret, key string) string{
// 	ciphertext, _ := hex.DecodeString(secret)
// 	keyByte := md5.Sum([]byte(key))
// 	block, err := aes.NewCipher(keyByte[:])
// 	if err != nil {
// 		panic("invalid decrypt key")
// 	}

// 	blockSize := block.BlockSize()
// 	if len(ciphertext) < blockSize {
// 		panic("ciphertext too short")
// 	}

// 	iv := []byte(ivString)
// 	if len(ciphertext)%blockSize != 0 {
// 		panic("ciphertext is not a multiple of the block size")
// 	}

// 	blockModel := cipher.NewCBCDecrypter(block, iv)

// 	plaintext := make([]byte, len(ciphertext))
// 	blockModel.CryptBlocks(plaintext, ciphertext)
// 	plaintext = PKCS5UnPadding(plaintext)

// 	return string(plaintext)
// }

//  // expressly complement algorithm
// func PKCS5Padding(src []byte, blockSize int) []byte {
//     padding := blockSize - len(src)%blockSize
//     padtext := bytes.Repeat([]byte{byte(padding)}, padding)
//     return append(src, padtext...)
// }

//  // expressly underweight algorithm
// func PKCS5UnPadding(src []byte) []byte {
//     length := len(src)
//     unpadding := int(src[length-1])
//     return src[:(length - unpadding)]
// }

// key, _ := hex.DecodeString(pKey)
// plaintext := []byte(pText)
// c := make([]byte, aes.BlockSize+len(plaintext))
// iv := c[:aes.BlockSize]

// block, err := aes.NewCipher(key)
// if err != nil {
// 	return ""
// }
// blockSize := block.BlockSize()
// plaintext = PKCS7Padding(plaintext, blockSize)
// blockMode := cipher.NewCBCEncrypter(block, iv)
// crypted := make([]byte, len(plaintext))
// blockMode.CryptBlocks(crypted, plaintext)
// return hex.EncodeToString(crypted)

// key, _ := hex.DecodeString(pkey)
// plaintext := []byte(pText)
// c := make([]byte, aes.BlockSize+len(plaintext))
// iv := c[:aes.BlockSize]

// block, err := aes.NewCipher(key)
// if err != nil {
// 	return "", ""
// }
// blockSize := block.BlockSize()
// blockMode := cipher.NewCBCDecrypter(block, iv[:blockSize])
// origData := make([]byte, len(plaintext))
// blockMode.CryptBlocks(origData, plaintext)
// origData = PKCS7UnPadding(origData)
// return string(origData), ""

// // PKCS7Padding :
// func PKCS7Padding(ciphertext []byte, blockSize int) []byte {
// 	padding := blockSize - len(ciphertext)%blockSize
// 	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
// 	return append(ciphertext, padtext...)
// }

// // PKCS7UnPadding :
// func PKCS7UnPadding(origData []byte) []byte {
// 	length := len(origData)
// 	unpadding := int(origData[length-1])
// 	return origData[:(length - unpadding)]
// }

// return ciphertext, nil

// bKey := []byte(pKey)

// test1 := html.EscapeString(pText)
// test2 := base64.StdEncoding.EncodeToString([]byte(html.EscapeString(pText)))

// fmt.Println("test1=", test1)
// fmt.Println("test2=", test2)

// bPlaintext := []byte(base64.StdEncoding.EncodeToString([]byte(html.EscapeString(pText)))) //base64 enc

// block, err := aes.NewCipher([]byte(bKey)) // AES 대칭키 암호화 블록 생성
// if err != nil {
// 	fmt.Println(err)
// 	return ""
// }

// if mod := len(bPlaintext) % aes.BlockSize; mod != 0 { // 블록 크기의 배수가 되어야함
// 	padding := make([]byte, aes.BlockSize-mod)  // 블록 크기에서 모자라는 부분을
// 	bPlaintext = append(bPlaintext, padding...) // 채워줌
// }

// ciphertext := make([]byte, aes.BlockSize+len(bPlaintext)) // 초기화 벡터 공간(aes.BlockSize)만큼 더 생성
// iv := ciphertext[:aes.BlockSize]                          // 부분 슬라이스로 초기화 벡터 공간을 가져옴
// if _, err := io.ReadFull(rand.Reader, iv); err != nil {   // 랜덤 값을 초기화 벡터에 넣어줌
// 	fmt.Println(err)
// 	return ""
// }

// mode := cipher.NewCBCEncrypter(block, iv)                // 암호화 블록과 초기화 벡터를 넣어서 암호화 블록 모드 인스턴스 생성
// mode.CryptBlocks(ciphertext[aes.BlockSize:], bPlaintext) // 암호화 블록 모드 인스턴스로 암호화

// return hex.EncodeToString(ciphertext)

// var errCd string = ""
// bKey := []byte(pkey)

// bPlaintext, err := hex.DecodeString(pText)
// if err != nil {
// 	fmt.Println(err)
// 	return "", errCd
// }

// block, err := aes.NewCipher([]byte(bKey)) // AES 대칭키 암호화 블록 생성
// if err != nil {
// 	errCd = "err"
// 	fmt.Println(err)
// 	errCd = "err"
// 	return "", errCd
// }

// if len(bPlaintext)%aes.BlockSize != 0 { // 블록 크기의 배수가 아니면 리턴
// 	fmt.Println("암호화된 데이터의 길이는 블록 크기의 배수가 되어야합니다.")
// 	errCd = "err"
// 	return "", errCd
// }

// iv := bPlaintext[:aes.BlockSize]        // 부분 슬라이스로 초기화 벡터 공간을 가져옴
// bPlaintext = bPlaintext[aes.BlockSize:] // 부분 슬라이스로 암호화된 데이터를 가져옴

// resultVal := make([]byte, len(bPlaintext)) // 평문 데이터를 저장할 공간 생성
// mode := cipher.NewCBCDecrypter(block, iv)  // 암호화 블록과 초기화 벡터를 넣어서
// // 복호화 블록 모드 인스턴스 생성
// mode.CryptBlocks(resultVal, bPlaintext) // 복호화 블록 모드 인스턴스로 복호화

// rPackage := strings.Fields(string(resultVal))
// fmt.Println("rPackage=", rPackage)
// test1 := SpaceStringsBuilder(strings.TrimSpace(string(resultVal)))
// fmt.Println("test1=", test1)

// fiResultVal, err := base64.StdEncoding.DecodeString(test1)
// if err != nil {
// 	fmt.Println(err)
// 	return "", errCd
// }

// test2 := string(fiResultVal)
// fmt.Println("test2=", test2)
// fmt.Println("test3=", html.UnescapeString(string(fiResultVal)))

// return html.UnescapeString(string(fiResultVal)), errCd
