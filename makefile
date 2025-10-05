build:
	go build -o bin/update-dns .
run:
	go run .
go:
	./bin/update-dns
compile:
	GOOS=linux GOARCH=arm GOARM=5 go build -o bin/update-dns-arm .
deploy:
	#ssh pizero "sudo systemctl stop update-dns"
	scp bin/update-dns-arm pizero:update-dns-arm
	scp update-dns.service pizero:update-dns.service
	scp update-dns.timer pizero:update-dns.timer

enable:
	ssh pizero "sudo cp update-dns.service /etc/systemd/system  && sudo cp update-dns.timer /etc/systemd/system && sudo systemctl enable update-dns.timer && sudo systemctl start update-dns.timer"

pi: compile deploy enable

test:
	go test

clean:
	rm bin/*
