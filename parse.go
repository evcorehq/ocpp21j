package ocpp21j

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"unicode/utf8"
)

// Rules of OCPP-J 2.1 that Parse and the constructors check, in the exact
// spec text.
const (
	// jsonRule is the character encoding rule of section 4.1.2.
	jsonRule = "The whole message consisting of wrapper and payload MUST be " +
		"valid JSON encoded with the UTF-8 (see [RFC3629]) character " +
		"encoding."
	// wrapperRule is the wrapper of section 4.1.
	wrapperRule = "Our actual OCPP message will be put into a wrapper that " +
		"at least contains the type of message, a unique message ID and " +
		"the payload, the OCPP message itself."
	// messageTypeRule is the last rule of section 4.1.3, as errata 2026-09
	// item 4.1 corrects it.
	messageTypeRule = "When a system receives a message with a Message Type " +
		"Number not in this list, it SHALL ignore the message."
	// callRule is the structure of a CALL, section 4.2.1.
	callRule = "A CALL always consists of 4 elements: The standard " +
		"elements MessageTypeId and MessageId, a specific Action that is " +
		"required on the other side and a payload, the arguments to the " +
		"Action."
	// callResultRule is the structure of a CALLRESULT, section 4.2.2.
	callResultRule = "A CALLRESULT always consists of 3 elements: The " +
		"standard elements MessageTypeId and MessageId and a payload, " +
		"containing the response to the Action in the original Call."
	// callErrorRule is the structure of a CALLERROR and a CALLRESULTERROR,
	// section 4.2.3.
	callErrorRule = "A CALLERROR and CALLRESULTERROR always consist of 5 " +
		"elements: The standard elements MessageTypeId and MessageId, an " +
		"errorCode string, an errorDescription string and an errorDetails " +
		"object."
	// sendRule is the structure of a SEND, section 4.2.4.
	sendRule = "A SEND always consists of the same 4 elements as a CALL " +
		"message: The standard elements MessageTypeId and MessageId, a " +
		"specific Action that is required on the other side and a payload, " +
		"the arguments to the Action."
	// messageIdTypeRule is the datatype of messageId in Table 4.
	messageIdTypeRule = "string[36]"
	// payloadRule is the first rule of section 4.1.5.
	payloadRule = "The Payload of a message is a JSON object containing the " +
		"arguments relevant to the Action. If there is no payload JSON " +
		"allows for two different notations: null or and empty object {}."
	// errorDetailsRule is the ErrorDetails row of Table 7.
	errorDetailsRule = "This JSON object describes error details in an " +
		"undefined way. If there are no error details you MUST fill in an " +
		"empty object {}."
	// errorDescriptionRule is the ErrorDescription row of Table 7.
	errorDescriptionRule = "Should be filled in if possible, otherwise a " +
		"clear empty string \"\"."
)

// Positions of the elements in a message (section 4.2).
const (
	messageTypeIndex      = 0
	messageIdIndex        = 1
	callActionIndex       = 2
	callPayloadIndex      = 3
	resultPayloadIndex    = 2
	errorCodeIndex        = 2
	errorDescriptionIndex = 3
	errorDetailsIndex     = 4
)

const (
	// unknownMessageType is the MessageType of a message whose type is not
	// known.
	unknownMessageType = 0
	// emptyLength is the length of an empty JSON array.
	emptyLength = 0
	// firstByte is the index of the first byte of a JSON value.
	firstByte = 0
	// jsonWhitespace is the insignificant whitespace of JSON (RFC 8259).
	jsonWhitespace = " \t\r\n"
	// jsonNull is the JSON literal null.
	jsonNull = "null"
	// objectStart is the first byte of a JSON object.
	objectStart = '{'
)

// decimalBase and messageTypeBits read a MessageTypeId as a decimal
// number of at most 8 bits, the size of [MessageType].
const (
	decimalBase     = 10
	messageTypeBits = 8
)

// Number of elements of each message type (section 4.2).
const (
	callLength       = 4
	callResultLength = 3
	callErrorLength  = 5
	// maxElements is the largest number of elements of a message.
	maxElements = callErrorLength
	// extraElement is one element more, which no message has.
	extraElement = 1
)

// Parse returns the [Message] in data: a [Call], a [CallResult], a
// [CallError], a [CallResultError] or a [Send]. It checks the wrapper of the
// message and the rules of OCPP-J 2.1 section 4, and keeps the Payload and
// the ErrorDetails as JSON text.
//
// Parse checks, in this order:
//  1. data is valid JSON encoded with UTF-8 (section 4.1.2) and a JSON
//     array with at least one element (section 4.1).
//  2. The first element, the MessageTypeId, is 2, 3, 4, 5 or 6 (Table 3).
//  3. The message has the number of elements of its type: 4 for a CALL and
//     a SEND, 3 for a CALLRESULT, 5 for a CALLERROR and a CALLRESULTERROR
//     (section 4.2).
//  4. Each element has its type: MessageId a string of at most 36
//     characters (Table 4), Action a string (Tables 5 and 8), Payload a JSON
//     object or null (section 4.1.5), errorCode a value of Table 9,
//     errorDescription a string of at most 255 characters and errorDetails
//     a JSON object (Table 7).
//     No text has the escape of half of a surrogate pair, such as "\ud800":
//     it stands for no character (section 4.1.2).
//
// It returns an error as soon as step 1, 2 or 3 fails. In step 4 it checks
// every element and joins one [*ValidationError] for each element that
// breaks a rule. The errors wrap [ErrInvalidMessage], except a wrong
// MessageTypeId, which wraps [ErrUnsupportedMessageType]: the application
// ignores such a message as a whole and does not answer it (section 4.1.3,
// errata 2026-09 item 4.1).
//
// Each error of steps 3 and 4 names the MessageType of the message, and its
// MessageId when it has a valid one, so that the application can answer the
// fault with a [CallError] or a [CallResultError].
//
// Parse accepts an Action that is not one of the 91 actions of OCPP 2.1;
// see [Action.IsValid].
//
//nolint:ireturn // Parse returns one of the five message types.
func Parse(data []byte) (Message, error) {
	elements, wrapperErr := parseWrapper(data)
	if wrapperErr != nil {
		return nil, wrapperErr
	}

	messageType, typeErr := parseMessageType(elements[messageTypeIndex])
	if typeErr != nil {
		return nil, typeErr
	}

	message, err := parseMessage(messageType, elements)
	if err != nil {
		identify(err, messageType, elements)

		return nil, err
	}

	return message, nil
}

// parseMessage returns the message of the given type in elements.
//
//nolint:ireturn // parseMessage returns one of the five message types.
func parseMessage(
	messageType MessageType,
	elements []json.RawMessage,
) (Message, error) {
	if messageType == MessageTypeCall {
		return parseCall(elements)
	}

	if messageType == MessageTypeCallResult {
		return parseCallResult(elements)
	}

	if messageType == MessageTypeSend {
		return parseSend(elements)
	}

	fields, fieldsErr := parseErrorFields(elements)
	if fieldsErr != nil {
		return nil, fieldsErr
	}

	if messageType == MessageTypeCallError {
		return CallError{fields: fields}, nil
	}

	return CallResultError{fields: fields}, nil
}

// identify sets the MessageType and the MessageId of the message in elements
// on each *ValidationError in err.
func identify(
	err error,
	messageType MessageType,
	elements []json.RawMessage,
) {
	causes := []error{err}
	if joined, isJoined := err.(interface{ Unwrap() []error }); isJoined {
		causes = joined.Unwrap()
	}

	messageId := readMessageId(elements)

	for _, cause := range causes {
		fault, isFault := errors.AsType[*ValidationError](cause)
		if isFault {
			fault.MessageType = messageType
			fault.MessageId = messageId
		}
	}
}

// readMessageId returns the MessageId in elements, or nil if there is no valid
// one.
func readMessageId(elements []json.RawMessage) *MessageId {
	if len(elements) <= messageIdIndex {
		return nil
	}

	messageId, err := parseMessageId(elements[messageIdIndex])
	if err != nil {
		return nil
	}

	return &messageId
}

// parseWrapper returns the elements of the JSON array in data.
func parseWrapper(data []byte) ([]json.RawMessage, error) {
	// Each element checks its own surrogate pairs, so that the error of a
	// Payload names the message to answer.
	if !utf8.Valid(data) || !json.Valid(data) {
		return nil, invalid(fieldMessage, string(data), jsonRule, section412)
	}

	// An array has room for one element more than a message can have, and
	// json.Unmarshal drops the others. A slice would keep all of them.
	var elements [maxElements + extraElement]json.RawMessage

	unmarshalErr := json.Unmarshal(data, &elements)
	if unmarshalErr != nil || elements[messageTypeIndex] == nil {
		return nil, invalid(fieldMessage, string(data), wrapperRule, section41)
	}

	count := slices.IndexFunc(elements[:], isMissing)
	if count < emptyLength {
		count = len(elements)
	}

	return elements[:count], nil
}

// isMissing tells whether the array of the message has no such element.
func isMissing(element json.RawMessage) bool {
	return element == nil
}

// parseMessageType returns the MessageTypeId in raw, if it is one of the
// Message Type Numbers of Table 3.
func parseMessageType(raw json.RawMessage) (MessageType, error) {
	number, parseErr := strconv.ParseUint(
		string(raw), decimalBase, messageTypeBits,
	)
	messageType := MessageType(number)

	if parseErr != nil || !messageType.IsValid() {
		return messageType, &ValidationError{
			Field:   fieldMessageTypeId,
			Value:   string(raw),
			Rule:    messageTypeRule,
			Section: section413,
			Err:     ErrUnsupportedMessageType,

			MessageType: unknownMessageType,
			MessageId:   nil,
		}
	}

	return messageType, nil
}

// checkLength returns an error if elements does not have length elements.
func checkLength(
	elements []json.RawMessage,
	length int,
	rule, section string,
) error {
	count := strconv.Itoa(len(elements)) + " elements"
	if len(elements) > maxElements {
		count = "more than " + strconv.Itoa(maxElements) + " elements"
	}

	if len(elements) != length {
		return invalid(fieldMessage, count, rule, section)
	}

	return nil
}

// parseRequest returns the MessageId, the Action and the Payload of a CALL
// or a SEND in elements: the two have the same 4 elements.
func parseRequest(
	elements []json.RawMessage,
	rule, actionTypeRule, section string,
) (MessageId, Action, error) {
	lengthErr := checkLength(elements, callLength, rule, section)
	if lengthErr != nil {
		return MessageId{}, "", lengthErr
	}

	messageId, idErr := parseMessageId(elements[messageIdIndex])
	action, actionErr := parseString(
		elements[callActionIndex], fieldAction, actionTypeRule, section,
	)

	payloadErr := checkPayload(elements[callPayloadIndex])

	err := errors.Join(idErr, actionErr, payloadErr)
	if err != nil {
		return MessageId{}, "", err
	}

	return messageId, Action(action), nil
}

// parseCall returns the Call in elements.
func parseCall(elements []json.RawMessage) (Call, error) {
	messageId, action, err := parseRequest(
		elements, callRule, actionRule, section421,
	)
	if err != nil {
		return Call{}, err
	}

	return Call{fields: requestFields{
		messageId: messageId,
		action:    action,
		payload:   elements[callPayloadIndex],
	}}, nil
}

// parseSend returns the Send in elements.
func parseSend(elements []json.RawMessage) (Send, error) {
	messageId, action, err := parseRequest(
		elements, sendRule, sendActionRule, section424,
	)
	if err != nil {
		return Send{}, err
	}

	return Send{fields: requestFields{
		messageId: messageId,
		action:    action,
		payload:   elements[callPayloadIndex],
	}}, nil
}

// parseCallResult returns the CallResult in elements.
func parseCallResult(elements []json.RawMessage) (CallResult, error) {
	lengthErr := checkLength(
		elements, callResultLength, callResultRule, section422,
	)
	if lengthErr != nil {
		return CallResult{}, lengthErr
	}

	messageId, idErr := parseMessageId(elements[messageIdIndex])
	payloadErr := checkPayload(elements[resultPayloadIndex])

	err := errors.Join(idErr, payloadErr)
	if err != nil {
		return CallResult{}, err
	}

	return CallResult{
		messageId: messageId,
		payload:   elements[resultPayloadIndex],
	}, nil
}

// parseErrorFields returns the elements of a CALLERROR or a CALLRESULTERROR
// in elements: the two have the same 5 elements.
func parseErrorFields(elements []json.RawMessage) (errorFields, error) {
	lengthErr := checkLength(
		elements, callErrorLength, callErrorRule, section423,
	)
	if lengthErr != nil {
		return errorFields{}, lengthErr
	}

	messageId, idErr := parseMessageId(elements[messageIdIndex])
	errorCode, codeErr := parseErrorCodeElement(elements[errorCodeIndex])
	description, descriptionErr := parseErrorDescription(
		elements[errorDescriptionIndex],
	)

	detailsErr := checkErrorDetails(elements[errorDetailsIndex])

	err := errors.Join(idErr, codeErr, descriptionErr, detailsErr)
	if err != nil {
		return errorFields{}, err
	}

	return errorFields{
		messageId:        messageId,
		errorCode:        errorCode,
		errorDescription: description,
		errorDetails:     elements[errorDetailsIndex],
	}, nil
}

// parseMessageId returns the MessageId in raw.
func parseMessageId(raw json.RawMessage) (MessageId, error) {
	value, stringErr := parseString(
		raw, fieldMessageId, messageIdTypeRule, section414,
	)
	if stringErr != nil {
		return MessageId{}, stringErr
	}

	return NewMessageId(value)
}

// parseErrorCodeElement returns the ErrorCode in raw.
func parseErrorCodeElement(raw json.RawMessage) (ErrorCode, error) {
	value, stringErr := parseString(
		raw, fieldErrorCode, errorCodeRule, section423,
	)
	if stringErr != nil {
		return "", stringErr
	}

	code, codeErr := ParseErrorCode(value)
	if codeErr != nil {
		// Report the element as received, with its quotes.
		return "", invalid(
			fieldErrorCode,
			string(raw),
			errorCodeRule,
			section423,
		)
	}

	return code, nil
}

// parseErrorDescription returns the ErrorDescription in raw.
func parseErrorDescription(raw json.RawMessage) (string, error) {
	value, stringErr := parseString(
		raw, fieldErrorDescription, errorDescriptionRule, section423,
	)
	if stringErr != nil {
		return "", stringErr
	}

	lengthErr := checkErrorDescription(value)
	if lengthErr != nil {
		return "", lengthErr
	}

	return value, nil
}

// parseString returns the JSON string in raw. It returns a
// *ValidationError for field with rule and section if raw is not a JSON
// string, and one with jsonRule if raw has half of a surrogate pair.
func parseString(
	raw json.RawMessage,
	field, rule, section string,
) (string, error) {
	var value string

	unmarshalErr := json.Unmarshal(raw, &value)
	if unmarshalErr != nil || raw[firstByte] != '"' {
		return "", invalid(field, string(raw), rule, section)
	}

	jsonErr := checkJSON(field, raw)
	if jsonErr != nil {
		return "", jsonErr
	}

	return value, nil
}

// checkJSON returns a *ValidationError for field if value is not valid
// JSON encoded with UTF-8 (section 4.1.2), as isJSON says.
func checkJSON(field string, value []byte) error {
	if !isJSON(value) {
		return invalid(field, string(value), jsonRule, section412)
	}

	return nil
}

// checkText returns a *ValidationError for field if value is not valid
// UTF-8 (section 4.1.2). json.Marshal would replace each invalid byte with
// U+FFFD and so change the value without an error.
func checkText(field, value string) error {
	if !utf8.ValidString(value) {
		return invalid(field, value, jsonRule, section412)
	}

	return nil
}

// checkPayload returns a *ValidationError for the Payload if payload is not
// valid JSON (section 4.1.2), or is not a JSON object or null (section
// 4.1.5).
func checkPayload(payload json.RawMessage) error {
	jsonErr := checkJSON(fieldPayload, payload)
	if jsonErr != nil {
		return jsonErr
	}

	value := bytes.Trim(payload, jsonWhitespace)
	if value[firstByte] != objectStart && string(value) != jsonNull {
		return invalid(fieldPayload, string(payload), payloadRule, section415)
	}

	return nil
}

// checkErrorDetails returns a *ValidationError for the ErrorDetails if
// details is not valid JSON (section 4.1.2) or not a JSON object (Table 7).
// null is not an object: "If there are no error details you MUST fill in an
// empty object {}."
func checkErrorDetails(details json.RawMessage) error {
	jsonErr := checkJSON(fieldErrorDetails, details)
	if jsonErr != nil {
		return jsonErr
	}

	if bytes.Trim(details, jsonWhitespace)[firstByte] != objectStart {
		return invalid(
			fieldErrorDetails, string(details), errorDetailsRule, section423,
		)
	}

	return nil
}

// marshalArray returns elements as a JSON array.
func marshalArray(elements ...any) ([]byte, error) {
	data, err := json.Marshal(elements)
	if err != nil {
		return nil, invalid(fieldMessage, "", jsonRule, section412)
	}

	return data, nil
}
