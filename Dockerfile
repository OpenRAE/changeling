FROM golang:1.25

COPY changeling /usr/bin
RUN adduser --disabled-password --gecos "" nonroot
USER nonroot:nonroot

CMD ["changeling"]
