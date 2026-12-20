sync-steamdeck:
	rsync -avh --delete --info=progress2 --exclude=".git" . deck@steamdeck:~/steamlog/