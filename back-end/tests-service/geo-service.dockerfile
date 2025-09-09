FROM alpine:3.21.1

RUN mkdir /app 

COPY testsApp /app 

CMD ["/app/testsApp"]
