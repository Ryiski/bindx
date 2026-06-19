package jsend

// HttpStatusCode is a numeric HTTP status code, or -1 for unset/unknown.
type HttpStatusCode int

const (
	StatusContinue                      HttpStatusCode = 100
	StatusProcessing                    HttpStatusCode = 102
	StatusEarlyHints                    HttpStatusCode = 103
	StatusOK                            HttpStatusCode = 200
	StatusCreated                       HttpStatusCode = 201
	StatusAccepted                      HttpStatusCode = 202
	StatusNonAuthoritativeInformation   HttpStatusCode = 203
	StatusPartialContent                HttpStatusCode = 206
	StatusMultiStatus                   HttpStatusCode = 207
	StatusAlreadyReported               HttpStatusCode = 208
	StatusIMUsed                        HttpStatusCode = 226
	StatusMultipleChoices               HttpStatusCode = 300
	StatusMovedPermanently              HttpStatusCode = 301
	StatusFound                         HttpStatusCode = 302
	StatusSeeOther                      HttpStatusCode = 303
	StatusUseProxy                      HttpStatusCode = 305
	StatusTemporaryRedirect             HttpStatusCode = 307
	StatusPermanentRedirect             HttpStatusCode = 308
	StatusBadRequest                    HttpStatusCode = 400
	StatusUnauthorized                  HttpStatusCode = 401
	StatusPaymentRequired               HttpStatusCode = 402
	StatusForbidden                     HttpStatusCode = 403
	StatusNotFound                      HttpStatusCode = 404
	StatusMethodNotAllowed              HttpStatusCode = 405
	StatusNotAcceptable                 HttpStatusCode = 406
	StatusProxyAuthenticationRequired   HttpStatusCode = 407
	StatusRequestTimeout                HttpStatusCode = 408
	StatusConflict                      HttpStatusCode = 409
	StatusGone                          HttpStatusCode = 410
	StatusLengthRequired                HttpStatusCode = 411
	StatusPreconditionFailed            HttpStatusCode = 412
	StatusPayloadTooLarge               HttpStatusCode = 413
	StatusURITooLong                    HttpStatusCode = 414
	StatusUnsupportedMediaType          HttpStatusCode = 415
	StatusRangeNotSatisfiable           HttpStatusCode = 416
	StatusExpectationFailed             HttpStatusCode = 417
	StatusMisdirectedRequest            HttpStatusCode = 421
	StatusUnprocessableEntity           HttpStatusCode = 422
	StatusLocked                        HttpStatusCode = 423
	StatusFailedDependency              HttpStatusCode = 424
	StatusTooEarly                      HttpStatusCode = 425
	StatusUpgradeRequired               HttpStatusCode = 426
	StatusPreconditionRequired          HttpStatusCode = 428
	StatusTooManyRequests               HttpStatusCode = 429
	StatusRequestHeaderFieldsTooLarge   HttpStatusCode = 431
	StatusUnavailableForLegalReasons    HttpStatusCode = 451
	StatusInternalServerError           HttpStatusCode = 500
	StatusNotImplemented                HttpStatusCode = 501
	StatusBadGateway                    HttpStatusCode = 502
	StatusServiceUnavailable            HttpStatusCode = 503
	StatusGatewayTimeout                HttpStatusCode = 504
	StatusHTTPVersionNotSupported       HttpStatusCode = 505
	StatusVariantAlsoNegotiates         HttpStatusCode = 506
	StatusInsufficientStorage           HttpStatusCode = 507
	StatusLoopDetected                  HttpStatusCode = 508
	StatusNotExtended                   HttpStatusCode = 510
	StatusNetworkAuthenticationRequired HttpStatusCode = 511
)

// ResolveHttpStatus resolves an HTTP status from a numeric code, a status name,
// or falls back to the provided default.
func ResolveHttpStatus(status any, defaultStatus any) HttpStatusCode {
	// Try numeric
	if s, ok := status.(HttpStatusCode); ok && s > 0 {
		return s
	}
	if s, ok := status.(int); ok && s > 0 {
		return HttpStatusCode(s)
	}

	// Fall back to default
	if s, ok := defaultStatus.(HttpStatusCode); ok && s > 0 {

		return s
	}
	if s, ok := defaultStatus.(int); ok && s > 0 {

		return HttpStatusCode(s)
	}

	return StatusInternalServerError
}
