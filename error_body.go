package openapi

import "reflect"

// UndecodableErrorBody is called by the generated clients when the body of an error response
// cannot be decoded into the error type of the operation, for example a 404 without
// ProblemDetails (3GPP TS 29.500 clause 5.2.7.2, NOTE 5) or a text/html page from a proxy. The
// client still returns the GenericOpenAPIError with the HTTP status and the raw body, instead of
// the decoding error. target is the error data structure the client tried to decode, such as
// *models.ProblemDetails: if it has an integer Status field that is still 0, it gets the HTTP
// status, so that a caller relaying it does not answer with status 0.
func UndecodableErrorBody(target any, status int) {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return
	}
	f := v.Elem().FieldByName("Status")
	if !f.IsValid() || !f.CanSet() {
		return
	}
	switch f.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if f.Int() == 0 && !f.OverflowInt(int64(status)) {
			f.SetInt(int64(status))
		}
	}
}
