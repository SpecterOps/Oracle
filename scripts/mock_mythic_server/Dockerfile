FROM alpine:latest

RUN apk add --no-cache python3 py3-pip
COPY . /app
RUN pip3 install --break-system-packages -r /app/requirements.txt

WORKDIR /app

EXPOSE 8000
CMD ["python3", "mock_mythic_server.py", "--aes-key", "0jJ0acPmHYW1MBoHyoqbvbPGFjYzewnVwj6B7bJsJ2U="]