#Multistage:
#Builder:
#During build = RUN
# Use Go 1.27.5 to build the application:
FROM golang:1.27.5 AS builder

# Set /app as the working directory in the image:
WORKDIR /app

#Copy dependencies files:
COPY go/go.mod go/go.sum ./

#Download the dependencies from go.mod and go.sum:
RUN go mod download

#Copy the GO src code into the build stage:
COPY go/cmd ./cmd
COPY go/internal ./internal

#Compile the application = build and make the executable:
RUN go build -o maxi-knows ./cmd/maxi-knows

RUN go build -o crawler ./cmd/crawler


#runtime:
#Use a small Debian image to run the compiled app:
FROM debian:bookworm-slim

# Install CA certificates for HTTPS requests:
RUN apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app/go

# Create a non-root user for running the application:
RUN useradd --create-home --uid 10001 appuser

#Copy the compiled executable from the builder stage:
COPY --from=builder /app/maxi-knows ./maxi-knows

COPY --from=builder /app/crawler ./crawler


#Copy templates and static files needed:
COPY go/templates ./templates
COPY go/static ./static

#Port:
EXPOSE 8080



# Run the application as a non-root user:
USER appuser

#After build / when the container starts = CMD
#Start the maxi-knows app when the container starts:
CMD ["./maxi-knows"]