# Educational HTTP-over-TCP Server in Go

A minimal HTTP/1.1 server built directly on top of raw Go TCP sockets (`net.Listener`) to demonstrate how the **RFC 9112** protocol works without the abstractions of Go's built-in `net/http` package.

* **References:** Built exactly to the specifications of [RFC 9112 - HTTP/1.1](https://www.rfc-editor.org/info/rfc9112/).
