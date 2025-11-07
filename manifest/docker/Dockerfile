FROM golang:1.23.6-alpine3.20 as base

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories
RUN apk add --no-cache tzdata
RUN go env -w GOPROXY=https://goproxy.cn,direct

FROM base as debug
RUN apk add --no-cache git make
RUN go install github.com/go-delve/delve/cmd/dlv@latest
ENV TZ Asia/Shanghai
WORKDIR /app

FROM base as builder
WORKDIR /app
WORKDIR $WORKDIR
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.sum,target=go.sum \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x

ARG BUILD_VERSION
ARG BUILD_DATE
ARG VCS_REF
ARG BUILT_IN_VAR_STR

RUN --mount=type=cache,id=gomod,target=/go/pkg/mod/ \
    --mount=type=cache,id=go-build,target=/root/.cache/go-build\
    --mount=type=bind,target=. \
    go build -o /ylian -trimpath -ldflags="-s -w \
       -X 'yinglianai.com/internal/cmd.buildVersion=$BUILD_VERSION' \
       -X 'yinglianai.com/internal/cmd.buildDate=$BUILD_DATE' \
       -X 'yinglianai.com/internal/cmd.gitCommit=$VCS_REF' \
       -X 'github.com/gogf/gf/v2/os/gbuild.builtInVarStr=$BUILT_IN_VAR_STR'" \
       main.go

FROM alpine:3.20
ENV WORKDIR /app
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && apk add --no-cache tzdata
ADD resource/public $WORKDIR/resource/public
ADD manifest/config $WORKDIR/manifest/config
ADD manifest/sql $WORKDIR/manifest/sql
COPY --from=builder /ylian /app/ylian

WORKDIR $WORKDIR
ENV TZ Asia/Shanghai
ENV PATH $PATH:$WORKDIR
CMD $WORKDIR/ylian

ARG BUILD_DATE
ARG VCS_REF
ARG DOCKER_NAME
ARG BUILD_VERSION
ENV VCS_REF $VCS_REF
ENV BUILD_DATE $BUILD_DATE
LABEL org.label-schema.schema-version="1.0" \
      org.label-schema.build-date=$BUILD_DATE \
      org.label-schema.name=$DOCKER_NAME \
      org.label-schema.vcs-ref=$VCS_REF \
      org.label-schema.version=$BUILD_VERSION
