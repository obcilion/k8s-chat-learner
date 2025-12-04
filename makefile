build:
	docker build -t k8s-chat .

run-dev:
	docker run -d -p 3000:3000 k8s-chat

stop-dev:
	docker stop $$(docker ps -q -f ancestor=k8s-chat)
