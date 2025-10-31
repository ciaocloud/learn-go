#FROM ubuntu:latest
FROM golang:latest
LABEL maintainer="xingw@splunk.com"

# RUN apt-get update && apt-get install sudo

# RUN apt-get update && apt-get install -y curl build-essential ca-certificates git && \
#    curl -s https://go.dev/dl/go1.20.3.linux-amd64.tar.gz | tar -v -C /usr/local -xz

#RUN apt-get update && apt-get install -y wget git gcc && \
#    wget -P /tmp https://go.dev/dl/go1.20.3.linux-amd64.tar.gz && \
#    tar -C /usr/local -xzf tmp/go1.20.3.linux-amd64.tar.gz
#ENV PATH="$PATH:/usr/local/go/bin"
ENV APP_ROOT="/toy-container" \
    VERSION="0.6"
#    GOOS="linux"
WORKDIR ${APP_ROOT}
COPY . ${APP_ROOT}
#ENTRYPOINT ["./START.sh"]
#CMD ["run", "main.go", "run"]