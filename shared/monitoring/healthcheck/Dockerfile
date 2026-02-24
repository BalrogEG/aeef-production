FROM alpine:3.19
RUN apk add --no-cache bash curl jq git
COPY healthcheck.sh /usr/local/bin/healthcheck.sh
RUN chmod +x /usr/local/bin/healthcheck.sh
ENV CHECK_INTERVAL=300
ENTRYPOINT ["/usr/local/bin/healthcheck.sh"]
