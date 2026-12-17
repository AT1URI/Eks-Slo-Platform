FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/slo-guard-operator ./main.go

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/slo-guard-operator /slo-guard-operator
USER 65532:65532
EXPOSE 8081

ENTRYPOINT ["/slo-guard-operator"]
