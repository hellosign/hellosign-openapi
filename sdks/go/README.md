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

## Callback verification

Decode the webhook's JSON form field into an EventCallbackRequest. Use
`EventCallbackHelper{}.IsValid(apiKey, &callback)` before classifying the
event with `GetCallbackType`. The hash covers the time and event type only.
See [EventCallbackExample](examples/EventCallbackExample.go).

## Example safety

Examples that change account resources require `DROPBOX_SIGN_CONFIRM` set
to the exact operation name, such as `TeamDelete`. Use a disposable account.
A confirmed operation can remove a team or incur charges. Keep this variable
scoped to one command.

The default HTTP client has a two-minute timeout. Configure your own client
for longer transfers. Debug logging reports the HTTP method and status only.
For multipart requests, null fields are omitted and empty file or URL lists
do not conflict. Downloads accept PDF, ZIP and generic binary responses.

Allow temporary disk space for multipart uploads and downloads. Uploads are
removed after dispatch. For downloads, close and remove the returned file
when finished. Read the HTTP response body before closing that file.

The standalone module includes tests and `bin/build-examples`. Generation
scripts and Docker wrappers live in the OpenAPI repository only.
