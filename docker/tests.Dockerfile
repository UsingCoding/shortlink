FROM gcr.io/distroless/static-debian12
ADD bin/tests /app/tests
ENTRYPOINT ["/app/tests"]