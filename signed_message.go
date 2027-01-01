package ocpp21j

import (
	"crypto"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
)

// Rules of section 7 for signed messages, in the exact spec text.
const (
	// signedActionRule is the SignedAction rule of section 7.1.
	signedActionRule = "The <SignedAction> field SHALL be the action name " +
		"(<Action>) with the string \"-Signed\" appended."
	// signedMessageRule is the scope of section 7: a CALLRESULT,
	// CALLERROR or CALLRESULTERROR has no Action to append "-Signed" to.
	signedMessageRule = "This section defines a method to digitally sign " +
		"any OCPP-J message. For each normal OCPP message an equivalent " +
		"signed message is defined that encapsulates the normal message, " +
		"and adds a digital signature."
	// signedPayloadRule is the serialization rule of section 7.1.
	signedPayloadRule = "The <SignedPayload> SHALL be encoded using the " +
		"Flattened JWS JSON Serialization syntax."
	// jwsPayloadRule is the JWS Payload rule of section 7.1.
	jwsPayloadRule = "The JWS Payload SHALL be the <Payload> from the " +
		"original message."
	// protectedHeaderRule is the JWS Protected Header rule of section 7.1.
	protectedHeaderRule = "The JWS Protected Header SHALL contain a field " +
		"called \"OCPPAction\" containing the name (<Action>) of the OCPP " +
		"action, and a field called \"OCPPMessageTypedId\" containing the " +
		"message ID (<MessageTypeId>)."
	// algorithmRule is the rule of section 7.3.
	algorithmRule = "For generating the digital signatures, the Charging " +
		"Station and CSMS SHALL use the following algorithms from the JSON " +
		"Web Algorithms standard [RFC7518], section 3.1: ES256, RS256, RS384."
	// certificateKeyRule is the x5t#S256 rule of section 7.4.
	certificateKeyRule = "Following the JSON Web Signatures standard " +
		"[RFC7515] the value of this field SHOULD be set to the SHA-256 hash " +
		"of the DER encoding of the signing certificate."
	// signatureRule is step 8 of RFC 7515, section 5.2, which section 7.2
	// leaves to the receiver: "It MAY perform additional actions that use
	// the digital signature."
	signatureRule = "Validate the JWS Signature against the JWS Signing " +
		"Input ASCII(BASE64URL(UTF8(JWS Protected Header)) || '.' || " +
		"BASE64URL(JWS Payload)) in the manner defined for the algorithm " +
		"being used."
)

// Names of section 7 and RFC 7515 that the signed messages use.
const (
	// signedSuffix is the string that section 7.1 appends to the Action.
	signedSuffix = "-Signed"
	// jwsSeparator joins the parts of the JWS Signing Input (RFC 7515,
	// section 5.1, step 5).
	jwsSeparator = "."
	// fieldSignedPayload is the Field of a [ValidationError] for the
	// <SignedPayload> of section 7.1.
	fieldSignedPayload = "SignedPayload"
	// Members of the Flattened JWS JSON Serialization (RFC 7515, section
	// 7.2.2).
	memberProtected  = "protected"
	memberPayload    = "payload"
	memberSignature  = "signature"
	memberSignatures = "signatures"
	memberHeader     = "header"
	// Header Parameters of the JWS Protected Header (section 7.1 and RFC
	// 7515, section 4.1).
	headerAlgorithm       = "alg"
	headerOCPPAction      = "OCPPAction"
	headerOCPPMessageType = "OCPPMessageTypedId"
	headerCertificateHash = "x5t#S256"
	headerCritical        = "crit"
	// Sections of OCPP-J 2.1 for the signed messages.
	section7  = "7"
	section71 = "7.1"
	section72 = "7.2"
	section73 = "7.3"
	section74 = "7.4"
)

// SignatureAlgorithm is a JWS "alg" value that section 7.3 allows for a
// signed message: "for OCPP the same algorithms SHALL be used as for the TLS
// connection used to secure communications".
//
// Spec: OCPP-J 2.1, section 7.3; RFC 7518, section 3.1.
type SignatureAlgorithm string

// [SignatureAlgorithm] values, as listed in OCPP-J 2.1, section 7.3.
const (
	// SignatureAlgorithmES256 is "ES256": ECDSA using P-256 and SHA-256.
	SignatureAlgorithmES256 SignatureAlgorithm = "ES256"
	// SignatureAlgorithmRS256 is "RS256": RSASSA-PKCS1-v1_5 using SHA-256.
	SignatureAlgorithmRS256 SignatureAlgorithm = "RS256"
	// SignatureAlgorithmRS384 is "RS384": RSASSA-PKCS1-v1_5 using SHA-384.
	SignatureAlgorithmRS384 SignatureAlgorithm = "RS384"
)

// IsValid reports whether the value is one of the 3 [SignatureAlgorithm]
// values of section 7.3. The match is case-sensitive.
func (a SignatureAlgorithm) IsValid() bool {
	switch a {
	case SignatureAlgorithmES256,
		SignatureAlgorithmRS256,
		SignatureAlgorithmRS384:
		return true
	default:
		return false
	}
}

// String returns the algorithm as written in the "alg" Header Parameter.
func (a SignatureAlgorithm) String() string {
	return string(a)
}

// IsSigned reports whether the Action is a <SignedAction> of section 7.1:
// an Action with the string "-Signed" appended, such as
// "BootNotification-Signed". The Action before "-Signed" can be any
// Action; [Action.IsValid] reports whether it is one of the 91.
//
// Spec: OCPP-J 2.1, section 7.1.
func (a Action) IsSigned() bool {
	return len(a) > len(signedSuffix) &&
		strings.HasSuffix(string(a), signedSuffix)
}

// protectedHeader is the JWS Protected Header that [Sign] writes.
type protectedHeader struct {
	algorithm       SignatureAlgorithm
	action          Action
	messageType     MessageType
	certificateHash string
}

// marshal returns the header as a JSON object, with the Header Parameter
// names of section 7.1 and RFC 7515.
func (h protectedHeader) marshal() []byte {
	parameters := map[string]any{
		headerAlgorithm:       h.algorithm,
		headerOCPPAction:      h.action,
		headerOCPPMessageType: h.messageType,
	}

	if h.certificateHash != "" {
		parameters[headerCertificateHash] = h.certificateHash
	}

	// Strings and a number always marshal.
	data, _ := json.Marshal(parameters) //nolint:errchkjson // See above.

	return data
}

// flattenedJWS is the Flattened JWS JSON Serialization that [Sign] writes
// (RFC 7515, section 7.2.2).
type flattenedJWS struct {
	Protected string `json:"protected"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

// Sign returns the signed message of section 7.1 that encapsulates message,
// a [Call] or a [Send]. The signed message has the same MessageId. Its
// Action is the Action of message with "-Signed" appended, and its Payload
// is the <SignedPayload>: the JWS of the Payload of message, in the
// Flattened JWS JSON Serialization (RFC 7515, section 7.2.2).
//
// The JWS Protected Header holds "alg" (algorithm), "OCPPAction" (the Action
// of message) and "OCPPMessageTypedId". Section 7.1 says that this field
// contains "the message ID (<MessageTypeId>)"; Sign writes the Message Type
// Number of message, 2 or 6, as the name of the field and the
// <MessageTypeId> placeholder say. When certificate is not nil, the header
// also holds "x5t#S256", the SHA-256 hash of certificate.Raw, the DER
// encoding of the signing certificate (section 7.4: the Charging Station
// and the CSMS "SHOULD include" it). The public key of certificate must be
// the public key of key.
//
// algorithm is one of the 3 values of section 7.3, and key must fit it: a
// P-256 ECDSA key for ES256, or an RSA key of 2048 bits or more for RS256
// and RS384 (RFC 7518, section 3.3). Section 7.4 leaves the choice of key
// to the application: "This section does not prescribe specific keys to be
// used for digital signatures."
//
// Sign returns a *ValidationError that wraps [ErrInvalidMessage] when
// message is not a Call or a Send (a CALLRESULT has no Action to append
// "-Signed" to), when its Action is empty or already ends with "-Signed", or
// when algorithm or key breaks section 7.3. It returns the error of key.Sign
// as it is, and an error that wraps [ErrInvalidSignature] when key returns an
// R or S that does not fit ES256.
//
// Spec: OCPP-J 2.1, sections 7.1, 7.3 and 7.4.
//
//nolint:ireturn // Sign returns a Call or a Send.
func Sign(
	message Message,
	algorithm SignatureAlgorithm,
	key crypto.Signer,
	certificate *x509.Certificate,
) (Message, error) {
	fields, err := signableFields(message)
	if err != nil {
		return nil, err
	}

	header, err := newProtectedHeader(
		message.MessageType(), fields.action, algorithm, key, certificate,
	)
	if err != nil {
		return nil, err
	}

	signedPayload, err := signPayload(header, fields.payload, key)
	if err != nil {
		return nil, err
	}

	return requestOf(message.MessageType(), requestFields{
		messageId: fields.messageId,
		action:    fields.action + signedSuffix,
		payload:   signedPayload,
	}), nil
}

// signableFields returns the elements of message, a Call or a Send whose
// Action is not signed yet.
func signableFields(message Message) (requestFields, error) {
	fields, isRequest := requestFieldsOf(message)
	if !isRequest {
		return requestFields{}, invalid(
			fieldMessage, "", signedMessageRule, section7,
		)
	}

	// The normal message needs an Action of its own, without the suffix.
	if fields.action == "" ||
		strings.HasSuffix(string(fields.action), signedSuffix) {
		return requestFields{}, invalid(
			fieldAction, string(fields.action), signedActionRule, section71,
		)
	}

	return fields, nil
}

// requestFieldsOf returns the elements of message when it is a Call or a
// Send.
func requestFieldsOf(message Message) (requestFields, bool) {
	switch message := message.(type) {
	case Call:
		return message.fields, true
	case Send:
		return message.fields, true
	default:
		var none requestFields

		return none, false
	}
}

// requestOf returns a Call or a Send with fields, by messageType.
//
//nolint:ireturn // A Call or a Send.
func requestOf(messageType MessageType, fields requestFields) Message {
	if messageType == MessageTypeSend {
		return Send{fields: fields}
	}

	return Call{fields: fields}
}

// isNilKey tells whether key is nil or holds a nil pointer, such as a key that
// was not loaded. Its Public method would panic.
func isNilKey(key crypto.Signer) bool {
	value := reflect.ValueOf(key)

	return !value.IsValid() ||
		value.Kind() == reflect.Pointer && value.IsNil()
}

// newProtectedHeader returns the JWS Protected Header of a signed message,
// after it checks algorithm, key and certificate.
func newProtectedHeader(
	messageType MessageType,
	action Action,
	algorithm SignatureAlgorithm,
	key crypto.Signer,
	certificate *x509.Certificate,
) (protectedHeader, error) {
	if isNilKey(key) {
		return protectedHeader{}, invalid(
			headerAlgorithm, algorithm.String(), algorithmRule, section73,
		)
	}

	err := checkKey(algorithm, key.Public(), ErrInvalidMessage)
	if err != nil {
		return protectedHeader{}, err
	}

	header := protectedHeader{
		algorithm:       algorithm,
		action:          action,
		messageType:     messageType,
		certificateHash: "",
	}

	if certificate != nil {
		if !samePublicKey(certificate.PublicKey, key.Public()) {
			return protectedHeader{}, invalid(
				headerCertificateHash, "", certificateKeyRule, section74,
			)
		}

		hash := sha256.Sum256(certificate.Raw)
		header.certificateHash = base64.RawURLEncoding.EncodeToString(hash[:])
	}

	return header, nil
}

// samePublicKey reports whether certificateKey and key are the same key.
func samePublicKey(certificateKey, key crypto.PublicKey) bool {
	equaler, hasEqual := certificateKey.(interface {
		Equal(x crypto.PublicKey) bool
	})

	return hasEqual && equaler.Equal(key)
}

// signPayload returns the <SignedPayload> of section 7.1: the Flattened JWS
// JSON Serialization of payload with header.
func signPayload(
	header protectedHeader,
	payload json.RawMessage,
	key crypto.Signer,
) (json.RawMessage, error) {
	headerJSON := header.marshal()

	jws := flattenedJWS{
		Protected: base64.RawURLEncoding.EncodeToString(headerJSON),
		Payload:   base64.RawURLEncoding.EncodeToString(payload),
		Signature: "",
	}

	signature, err := signInput(
		header.algorithm, key, []byte(jws.Protected+jwsSeparator+jws.Payload),
	)
	if err != nil {
		return nil, err
	}

	jws.Signature = base64.RawURLEncoding.EncodeToString(signature)

	// A struct of strings always marshals.
	signedPayload, _ := json.Marshal(jws) //nolint:errchkjson // See above.

	return signedPayload, nil
}

// ExtractSigned returns the normal message that message, a signed [Call] or
// [Send] of section 7.1, encapsulates, and its [Signature]. Section 7.2:
// "When a Charging Station or CSMS receives a signed message, it SHALL
// extract the encapsulated normal message. It SHALL process it normally".
// ExtractSigned does not check the signature: call [Signature.Verify] for
// that.
//
// The normal message has the MessageType and the MessageId of message, the
// Action without "-Signed", and the JWS Payload as its Payload.
// ExtractSigned checks the rules of section 7.1:
//   - The Action of message ends in one "-Signed" (see [Action.IsSigned]).
//   - The Payload is a Flattened JWS JSON Serialization: a JSON object with
//     the string members "protected", "payload" and "signature", in
//     base64url, and no "signatures" member (RFC 7515, section 7.2.2).
//   - Its member "header", when present, is a JSON object with at least one
//     Header Parameter. None is "crit" or also in the JWS Protected Header
//     (RFC 7515, sections 4.1.11 and 7.2.1). It is not signed, so
//     ExtractSigned uses none of its values.
//   - The JWS Protected Header is a JSON object with "alg", one of the 3
//     values of section 7.3, and "OCPPAction", the Action without
//     "-Signed".
//   - It has "OCPPMessageTypedId". Section 7.1 says that it contains "the
//     message ID (<MessageTypeId>)", so ExtractSigned accepts either the
//     Message Type Number of message or its MessageId.
//   - "x5t#S256", when present, is the base64url of a SHA-256 hash.
//   - It has no "crit": this package understands no JWS extension (RFC
//     7515, section 4.1.11).
//   - The JWS Payload is a valid Payload (section 4.1.5).
//
// Each broken rule is a *ValidationError that wraps [ErrInvalidMessage].
// Section 7 gives no ErrorCode for it.
//
// Spec: OCPP-J 2.1, sections 7.1 and 7.2.
//
//nolint:ireturn // ExtractSigned returns a Call or a Send.
func ExtractSigned(message Message) (Message, Signature, error) {
	fields, isRequest := requestFieldsOf(message)
	if !isRequest {
		return nil, Signature{}, invalid(
			fieldMessage, "", signedMessageRule, section7,
		)
	}

	action := Action(strings.TrimSuffix(string(fields.action), signedSuffix))

	if !fields.action.IsSigned() ||
		strings.HasSuffix(string(action), signedSuffix) {
		return nil, Signature{}, invalid(
			fieldAction, string(fields.action), signedActionRule, section71,
		)
	}

	payload, signature, err := readSignedPayload(
		fields.payload, message.MessageType(), fields.messageId, action,
	)
	if err != nil {
		return nil, Signature{}, err
	}

	return requestOf(message.MessageType(), requestFields{
		messageId: fields.messageId,
		action:    action,
		payload:   payload,
	}), signature, nil
}

// readSignedPayload returns the JWS Payload and the Signature of the
// <SignedPayload> of a signed message.
func readSignedPayload(
	signedPayload json.RawMessage,
	messageType MessageType,
	messageId MessageId,
	action Action,
) (json.RawMessage, Signature, error) {
	var jws map[string]json.RawMessage

	err := json.Unmarshal(signedPayload, &jws)
	if err != nil || jws == nil || jws[memberSignatures] != nil {
		return nil, Signature{}, invalid(
			fieldSignedPayload, string(signedPayload), signedPayloadRule,
			section71,
		)
	}

	header, protected, headerErr := readJWSMember(jws, memberProtected)
	payload, encodedPayload, payloadErr := readJWSMember(jws, memberPayload)
	value, _, signatureErr := readJWSMember(jws, memberSignature)

	err = errors.Join(headerErr, payloadErr, signatureErr)
	if err != nil {
		return nil, Signature{}, err
	}

	signature, err := readProtectedHeader(header, messageType, messageId,
		action)
	if err == nil {
		err = checkUnprotectedHeader(jws, header)
	}

	if err != nil {
		return nil, Signature{}, err
	}

	err = checkPayload(payload)
	if err != nil {
		return nil, Signature{}, invalid(
			fieldSignedPayload+jwsSeparator+memberPayload, string(payload),
			jwsPayloadRule, section71,
		)
	}

	signature.signingInput = []byte(protected + jwsSeparator + encodedPayload)
	signature.value = value

	return payload, signature, nil
}

// checkUnprotectedHeader checks the JWS Unprotected Header of jws, if there is
// one, against the JWS Protected Header protected. "The Header Parameter names
// in the two locations MUST be disjoint" (RFC 7515, section 7.2.1), and "crit"
// "MUST be integrity protected" (section 4.1.11).
func checkUnprotectedHeader(
	jws map[string]json.RawMessage,
	protected []byte,
) error {
	const none = 0

	raw, present := jws[memberHeader]
	if !present {
		return nil
	}

	var unprotected, signed map[string]json.RawMessage

	err := errors.Join(
		json.Unmarshal(raw, &unprotected), json.Unmarshal(protected, &signed),
	)
	valid := err == nil && len(unprotected) > none

	for name := range unprotected {
		_, twice := signed[name]
		valid = valid && !twice && name != headerCritical
	}

	if !valid {
		return invalid(
			fieldSignedPayload+jwsSeparator+memberHeader, string(raw),
			signedPayloadRule, section71,
		)
	}

	return nil
}

// readProtectedHeader returns the Signature with the Header Parameters of
// the JWS Protected Header header, after it checks them.
func readProtectedHeader(
	header []byte,
	messageType MessageType,
	messageId MessageId,
	action Action,
) (Signature, error) {
	const field = fieldSignedPayload + jwsSeparator + memberProtected

	var parameters map[string]json.RawMessage

	err := json.Unmarshal(header, &parameters)
	if err != nil || parameters == nil || !isJSON(header) {
		return Signature{}, invalid(field, string(header), signedPayloadRule,
			section71)
	}

	if parameters[headerCritical] != nil ||
		!sameString(parameters[headerOCPPAction], action.String()) ||
		!isMessageTypeId(parameters[headerOCPPMessageType], messageType,
			messageId) {
		return Signature{}, invalid(field, string(header),
			protectedHeaderRule, section71)
	}

	return readSignatureHeader(parameters)
}

// readSignatureHeader returns the Signature with the "alg" and "x5t#S256"
// Header Parameters of parameters.
func readSignatureHeader(
	parameters map[string]json.RawMessage,
) (Signature, error) {
	var algorithm SignatureAlgorithm

	raw := parameters[headerAlgorithm]
	if json.Unmarshal(raw, &algorithm) != nil || !algorithm.IsValid() {
		return Signature{}, invalid(headerAlgorithm, string(raw),
			algorithmRule, section73)
	}

	signature := Signature{
		algorithm:       algorithm,
		certificateHash: nil,
		signingInput:    nil,
		value:           nil,
	}

	raw, present := parameters[headerCertificateHash]
	if !present {
		return signature, nil
	}

	var text string

	err := json.Unmarshal(raw, &text)
	hash, isValid := decodeBase64URL(text)

	if err != nil || !isValid || len(hash) != sha256.Size {
		return Signature{}, invalid(headerCertificateHash, string(raw),
			certificateKeyRule, section74)
	}

	signature.certificateHash = hash

	return signature, nil
}

// sameString reports whether raw is the JSON string want.
func sameString(raw json.RawMessage, want string) bool {
	var text string

	return json.Unmarshal(raw, &text) == nil && text == want
}

// isMessageTypeId reports whether raw, the "OCPPMessageTypedId" Header
// Parameter, is the Message Type Number messageType or the MessageId
// messageId.
func isMessageTypeId(
	raw json.RawMessage,
	messageType MessageType,
	messageId MessageId,
) bool {
	var number MessageType

	if json.Unmarshal(raw, &number) == nil {
		return number == messageType
	}

	return sameString(raw, messageId.String())
}
