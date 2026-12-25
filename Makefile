sync-steamdeck:
	GOOS=linux GOARCH=amd64 go build -o ./bin/steamlog .
	rsync -avh --delete --info=progress2 --exclude=".git" . deck@steamdeck:~/steamlog/

sync-windows:
	GOOS=windows GOARCH=amd64 go build -o ./bin/steamlog.exe .
	COPYFILE_DISABLE=1 tar --no-xattrs --exclude=".git" --exclude=".DS_Store" -cf - . | ssh matth@100.95.240.117 "(if not exist steamlog mkdir steamlog) && tar -xf - -C steamlog"
