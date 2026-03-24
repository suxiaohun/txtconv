APP_NAME := txtconv
APP_ID := com.example.txtconv

.PHONY: linux windows android clean

run:
	@go run .

linux:
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o $(APP_NAME) .

windows:
	CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc GOOS=windows GOARCH=amd64 go build -o $(APP_NAME).exe .

android:
	fyne package -os android -app-id com.example.txtconv

clean:
	rm -f $(APP_NAME) $(APP_NAME).exe $(APP_NAME).apk
