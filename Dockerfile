FROM scratch
COPY portpulse /portpulse
ENTRYPOINT ["/portpulse"]
