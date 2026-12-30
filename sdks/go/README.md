# Dropbox Sign Go SDK

The root package is `dropboxsign` at `github.com/hellosign/dropbox-sign-go`.
Use Go 1.23 or newer. The [account example](examples/AccountGetExample.go)
reads an API key from `DROPBOX_SIGN_API_KEY`. Pass it as the Basic username
with an empty password. For OAuth, use `sign.ContextAccessToken` with a
bearer token in place of the Basic context value. Supply a context deadline
or configure `Configuration.HTTPClient` with a timeout.

## Working with documents

- Pass URLs for JSON or open local files for multipart. Supplying both
  alternatives returns an error. An empty file slice selects JSON. A nil
  element in a nonempty slice fails before dispatch.
- The SDK reads from each file's current position. Close your own uploads
  and rewind them before reuse. See [Signature Request Send](examples/SignatureRequestSendExample.go).
- A successful [file download](examples/SignatureRequestFilesExample.go)
  returns a temporary file positioned at the beginning. Close it and remove
  its path when done. For HTTP errors use `errors.As` with
  `*sign.GenericOpenAPIError` and inspect `Body()` and the HTTP status.
- Use `sign.SignerIndex(0)` for an integer and `sign.SignerString("sender")`
  for a string. Concrete field values expose `AsBase()` for mixed arrays.
  Use `GetActualInstance()` and a type switch on decoded fields.

## Development

In the OpenAPI checkout run `./build` followed by `./generate-sdks -t go`.
This stages fixtures, compiles each example separately and runs the tests in
Docker. Use `sdks/go/bin/go go test -mod=readonly ./...` for a focused rerun.
The templates override OpenAPI Generator v7.26.0. Make changes in templates,
the staging scripts or shared helpers, then regenerate.
