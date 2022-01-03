Blockchain APIs
----
> IoT, Voting... 등 시스템과 연동하여 Hyperledger Fabric, Reapchain 등의 블록체인 연동을 위한 Restful API 제공

## Requirements
For building and running the application you need:

- Go SDK 1.15 이상
- docker
- docker-compose

## Install & Build & Run the Application
```
docker-compose up -d
```

## Down the Application
```
docker-compose down
```

## docker container start & Stop the Application
-  stop
```
docker container stop CONTAINER
```
-  start
```
docker container start CONTAINER
```

## Project Structure

| Path  | Description |
|---|:---:|
| `com` | project source codes, common const, interface, model, service |
| `database` | DB config, db model |
| `docks` | Swagger (unused) |
| `extlib` | binary library (unused) |
| `iotapi` | project source codes, iot blockchain for API |
| `keys` | service keys, firebase, cloud keys, sms... Etc |
| `lib` | Hyperledger-SDK, utility... Environment-specific resource files |
| `scripts` | gin shell script (unused) |
| `templates` | gin html templet files |
| `view` | gin view html files |
| `web` | gin web route files |
| `webresource` | web css, font, images, js files |
| `.env` |  Environment-specific resource files(unused) |
| `config.yml` |  Environment-specific resource files, real, develop, local |
| `main.go` | go main file |

## fabric client sdk MSP 설정
```
fabric-explorer설치된 폴더(/home/reappay/middleware/fabric-explorer/crypto\peerOrganizations\org#.fabric.reappay.net\users\Admin@org#.fabric.reappay.net)의
Admin@org#.fabric.reappay.net 디렉토리(org1...#)를 로컬 msp\peerOrganizations\org#.fabric.reappay.net로 복사
```
```
fabric-explorer설치된 폴더(/home/reappay/middleware/fabric-explorer/crypto\peerOrganizations\org#.fabric.reappay.net)의
connection-org#.yaml 파일을 로컬 msp\peerOrganizations\org#.fabric.reappay.net로 복사
```

.
