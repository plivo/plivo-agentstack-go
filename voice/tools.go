package voice

import "fmt"

// ---------------------------------------------------------------------------
// Simple tools (customer-side, single-shot)
// ---------------------------------------------------------------------------

// EndCall is a prebuilt tool that lets the LLM end the call gracefully.
//
// The LLM decides when the conversation is done and invokes this tool.
// The agent speaks a goodbye message, returns the tool result, then hangs up.
type EndCall struct {
	GoodbyeMessage string
	Tool           map[string]interface{}
	Instructions   string
}

// NewEndCall creates an EndCall tool with the given goodbye message.
// If goodbyeMessage is empty, it defaults to "Thank you for calling. Goodbye!".
func NewEndCall(goodbyeMessage string) *EndCall {
	if goodbyeMessage == "" {
		goodbyeMessage = "Thank you for calling. Goodbye!"
	}
	return &EndCall{
		GoodbyeMessage: goodbyeMessage,
		Tool: map[string]interface{}{
			"name": "end_call",
			"description": "End the call. Use when the conversation is complete, " +
				"the user says goodbye, or there is nothing more to discuss.",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"reason": map[string]interface{}{
						"type":        "string",
						"description": "Brief reason for ending the call",
					},
				},
				"required": []string{},
			},
		},
		Instructions: "When the conversation is complete or the user wants to end the call, " +
			"use the end_call tool. Do not hang up without calling this tool first.",
	}
}

// Match returns true if the event is an end_call tool invocation.
func (e *EndCall) Match(event *ToolCall) bool {
	return event.Name == "end_call"
}

// Handle speaks the goodbye message, sends the tool result, and hangs up.
// Returns the reason provided by the LLM.
func (e *EndCall) Handle(session *Session, event *ToolCall) string {
	reason := "conversation complete"
	if r, ok := event.Arguments["reason"].(string); ok && r != "" {
		reason = r
	}
	session.Speak(e.GoodbyeMessage)
	session.SendToolResult(event.ID, map[string]interface{}{"status": "ending", "reason": reason})
	session.Hangup()
	return reason
}

// SendDtmfTool is a prebuilt tool that lets the LLM send DTMF digits on the call.
//
// Named SendDtmfTool (not SendDtmf) to avoid collision with Session.SendDtmf.
type SendDtmfTool struct {
	Tool         map[string]interface{}
	Instructions string
}

// NewSendDtmfTool creates a SendDtmfTool.
func NewSendDtmfTool() *SendDtmfTool {
	return &SendDtmfTool{
		Tool: map[string]interface{}{
			"name": "send_dtmf",
			"description": "Send DTMF digits on the call. Use to navigate IVR menus, " +
				"enter PINs, or interact with automated phone systems. " +
				"Digits can include 0-9, *, and #.",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"digits": map[string]interface{}{
						"type":        "string",
						"description": "DTMF digits to send (e.g. '1', '123#', '*9')",
					},
				},
				"required": []string{"digits"},
			},
		},
		Instructions: "You can send DTMF tones using the send_dtmf tool. " +
			"When navigating an IVR or phone menu, listen to the options " +
			"and send the appropriate digit(s).",
	}
}

// Match returns true if the event is a send_dtmf tool invocation.
func (t *SendDtmfTool) Match(event *ToolCall) bool {
	return event.Name == "send_dtmf"
}

// Handle sends the DTMF digits and returns them. Returns empty string on error.
func (t *SendDtmfTool) Handle(session *Session, event *ToolCall) string {
	digits, _ := event.Arguments["digits"].(string)
	if digits == "" {
		session.SendToolError(event.ID, "No digits provided")
		return ""
	}
	session.SendDtmf(digits)
	session.SendToolResult(event.ID, map[string]interface{}{"status": "sent", "digits": digits})
	return digits
}

// WarmTransferOption configures a WarmTransfer tool.
type WarmTransferOption func(*WarmTransfer)

// WithHoldMessage sets the hold message spoken before transfer.
func WithHoldMessage(msg string) WarmTransferOption {
	return func(t *WarmTransfer) { t.HoldMessage = msg }
}

// WithDialMode sets the dial mode (e.g. "parallel", "sequential").
func WithDialMode(mode string) WarmTransferOption {
	return func(t *WarmTransfer) { t.DialMode = mode }
}

// WithTimeout sets the transfer timeout in seconds.
func WithTimeout(seconds int) WarmTransferOption {
	return func(t *WarmTransfer) { t.Timeout = seconds }
}

// WithToolName sets the tool name used for the transfer tool.
func WithToolName(name string) WarmTransferOption {
	return func(t *WarmTransfer) {
		t.ToolName = name
		t.Tool["name"] = name
	}
}

// WarmTransfer is a prebuilt tool that lets the LLM initiate a warm transfer
// to a human agent. The LLM calls the transfer tool with a reason. The handler
// speaks a hold message to the caller, then transfers the call.
type WarmTransfer struct {
	Destination  []string
	HoldMessage  string
	DialMode     string
	Timeout      int
	ToolName     string
	Tool         map[string]interface{}
	Instructions string
}

// NewWarmTransfer creates a WarmTransfer tool for the given destination(s).
// The destination can be a single phone number; it will be wrapped in a slice.
func NewWarmTransfer(destination string, options ...WarmTransferOption) *WarmTransfer {
	t := &WarmTransfer{
		Destination: []string{destination},
		HoldMessage: "Let me connect you with a specialist. One moment please.",
		DialMode:    "parallel",
		Timeout:     30,
		ToolName:    "transfer_to_human",
		Tool: map[string]interface{}{
			"name": "transfer_to_human",
			"description": "Transfer the call to a human agent. Use when the user " +
				"requests a human, or when you cannot resolve their issue.",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"reason": map[string]interface{}{
						"type":        "string",
						"description": "Brief reason for the transfer",
					},
				},
				"required": []string{"reason"},
			},
		},
		Instructions: "If the user asks to speak with a human, a manager, or a real person, " +
			"or if you cannot resolve their issue, use the transfer_to_human tool. " +
			"Briefly explain why you are transferring before doing so.",
	}
	for _, opt := range options {
		opt(t)
	}
	return t
}

// Match returns true if the event matches this transfer tool's name.
func (t *WarmTransfer) Match(event *ToolCall) bool {
	return event.Name == t.ToolName
}

// Handle speaks the hold message, initiates the transfer, and returns the reason.
// Returns empty string if no destination is configured.
func (t *WarmTransfer) Handle(session *Session, event *ToolCall) string {
	reason := "user requested transfer"
	if r, ok := event.Arguments["reason"].(string); ok && r != "" {
		reason = r
	}
	if t.HoldMessage != "" {
		session.Speak(t.HoldMessage)
	}
	if len(t.Destination) == 0 || (len(t.Destination) == 1 && t.Destination[0] == "") {
		session.SendToolError(event.ID, "No transfer destination configured")
		return ""
	}
	session.Transfer(t.Destination, t.DialMode, t.Timeout, "")
	session.SendToolResult(event.ID, map[string]interface{}{"status": "transferring", "reason": reason})
	return reason
}

// ---------------------------------------------------------------------------
// Agent tools (server-side sub-agents, multi-turn collection)
// ---------------------------------------------------------------------------

// CollectEmail is an agent tool that collects and verifies an email address
// via a server-side sub-agent with multi-turn collection and validation.
type CollectEmail struct {
	config map[string]interface{}
}

// CollectEmailOption configures a CollectEmail tool.
type CollectEmailOption func(*CollectEmail)

// NewCollectEmail creates a CollectEmail agent tool.
func NewCollectEmail(options ...CollectEmailOption) *CollectEmail {
	c := &CollectEmail{
		config: map[string]interface{}{
			"tool_name":            "collect_email",
			"tool_description":     "Collect an email address from the user.",
			"require_confirmation": true,
			"on_enter_message":     "Ask the user to provide their email address.",
			"timeout_s":            60.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectEmailToolName sets the tool name.
func WithCollectEmailToolName(name string) CollectEmailOption {
	return func(c *CollectEmail) { c.config["tool_name"] = name }
}

// WithCollectEmailToolDescription sets the tool description.
func WithCollectEmailToolDescription(desc string) CollectEmailOption {
	return func(c *CollectEmail) { c.config["tool_description"] = desc }
}

// WithCollectEmailConfirmation sets whether confirmation is required.
func WithCollectEmailConfirmation(v bool) CollectEmailOption {
	return func(c *CollectEmail) { c.config["require_confirmation"] = v }
}

// WithCollectEmailOnEnterMessage sets the on_enter_message.
func WithCollectEmailOnEnterMessage(msg string) CollectEmailOption {
	return func(c *CollectEmail) { c.config["on_enter_message"] = msg }
}

// WithCollectEmailInstructions sets custom instructions.
func WithCollectEmailInstructions(inst string) CollectEmailOption {
	return func(c *CollectEmail) { c.config["instructions"] = inst }
}

// WithCollectEmailTimeout sets the timeout in seconds.
func WithCollectEmailTimeout(s float64) CollectEmailOption {
	return func(c *CollectEmail) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectEmail) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_email", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectEmail) PromptHint() string {
	return fmt.Sprintf("When you need the user's email, use the %s tool.", c.config["tool_name"])
}

// CollectAddress is an agent tool that collects and verifies a mailing address
// via a server-side sub-agent.
type CollectAddress struct {
	config map[string]interface{}
}

// CollectAddressOption configures a CollectAddress tool.
type CollectAddressOption func(*CollectAddress)

// NewCollectAddress creates a CollectAddress agent tool.
func NewCollectAddress(options ...CollectAddressOption) *CollectAddress {
	c := &CollectAddress{
		config: map[string]interface{}{
			"tool_name":            "collect_address",
			"tool_description":     "Collect a mailing address from the user.",
			"require_confirmation": true,
			"on_enter_message":     "Ask the user to provide their mailing address.",
			"timeout_s":            60.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectAddressToolName sets the tool name.
func WithCollectAddressToolName(name string) CollectAddressOption {
	return func(c *CollectAddress) { c.config["tool_name"] = name }
}

// WithCollectAddressToolDescription sets the tool description.
func WithCollectAddressToolDescription(desc string) CollectAddressOption {
	return func(c *CollectAddress) { c.config["tool_description"] = desc }
}

// WithCollectAddressConfirmation sets whether confirmation is required.
func WithCollectAddressConfirmation(v bool) CollectAddressOption {
	return func(c *CollectAddress) { c.config["require_confirmation"] = v }
}

// WithCollectAddressOnEnterMessage sets the on_enter_message.
func WithCollectAddressOnEnterMessage(msg string) CollectAddressOption {
	return func(c *CollectAddress) { c.config["on_enter_message"] = msg }
}

// WithCollectAddressInstructions sets custom instructions.
func WithCollectAddressInstructions(inst string) CollectAddressOption {
	return func(c *CollectAddress) { c.config["instructions"] = inst }
}

// WithCollectAddressTimeout sets the timeout in seconds.
func WithCollectAddressTimeout(s float64) CollectAddressOption {
	return func(c *CollectAddress) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectAddress) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_address", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectAddress) PromptHint() string {
	return fmt.Sprintf("When you need the user's address, use the %s tool.", c.config["tool_name"])
}

// CollectDigits is an agent tool that collects a sequence of digits via DTMF
// or voice. Supports both keypad tones and spoken digits.
type CollectDigits struct {
	config map[string]interface{}
}

// CollectDigitsOption configures a CollectDigits tool.
type CollectDigitsOption func(*CollectDigits)

// NewCollectDigits creates a CollectDigits agent tool.
func NewCollectDigits(numDigits int, label string, options ...CollectDigitsOption) *CollectDigits {
	if label == "" {
		label = "digits"
	}
	c := &CollectDigits{
		config: map[string]interface{}{
			"tool_name":            "collect_digits",
			"tool_description":     fmt.Sprintf("Collect %s from the user.", label),
			"num_digits":           numDigits,
			"label":                label,
			"require_confirmation": true,
			"on_enter_message":     fmt.Sprintf("Ask the user to provide their %s.", label),
			"timeout_s":            60.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectDigitsToolName sets the tool name.
func WithCollectDigitsToolName(name string) CollectDigitsOption {
	return func(c *CollectDigits) { c.config["tool_name"] = name }
}

// WithCollectDigitsToolDescription sets the tool description.
func WithCollectDigitsToolDescription(desc string) CollectDigitsOption {
	return func(c *CollectDigits) { c.config["tool_description"] = desc }
}

// WithCollectDigitsConfirmation sets whether confirmation is required.
func WithCollectDigitsConfirmation(v bool) CollectDigitsOption {
	return func(c *CollectDigits) { c.config["require_confirmation"] = v }
}

// WithCollectDigitsOnEnterMessage sets the on_enter_message.
func WithCollectDigitsOnEnterMessage(msg string) CollectDigitsOption {
	return func(c *CollectDigits) { c.config["on_enter_message"] = msg }
}

// WithCollectDigitsInstructions sets custom instructions.
func WithCollectDigitsInstructions(inst string) CollectDigitsOption {
	return func(c *CollectDigits) { c.config["instructions"] = inst }
}

// WithCollectDigitsTimeout sets the timeout in seconds.
func WithCollectDigitsTimeout(s float64) CollectDigitsOption {
	return func(c *CollectDigits) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectDigits) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_digits", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectDigits) PromptHint() string {
	label := "digits"
	if l, ok := c.config["label"].(string); ok {
		label = l
	}
	return fmt.Sprintf("When you need the user's %s, use the %s tool.", label, c.config["tool_name"])
}

// CollectPhone is an agent tool that collects and verifies a phone number
// via a server-side sub-agent.
type CollectPhone struct {
	config map[string]interface{}
}

// CollectPhoneOption configures a CollectPhone tool.
type CollectPhoneOption func(*CollectPhone)

// NewCollectPhone creates a CollectPhone agent tool.
func NewCollectPhone(options ...CollectPhoneOption) *CollectPhone {
	c := &CollectPhone{
		config: map[string]interface{}{
			"tool_name":            "collect_phone",
			"tool_description":     "Collect a phone number from the user.",
			"require_confirmation": true,
			"on_enter_message":     "Ask the user to provide their phone number.",
			"timeout_s":            60.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectPhoneToolName sets the tool name.
func WithCollectPhoneToolName(name string) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["tool_name"] = name }
}

// WithCollectPhoneToolDescription sets the tool description.
func WithCollectPhoneToolDescription(desc string) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["tool_description"] = desc }
}

// WithCollectPhoneConfirmation sets whether confirmation is required.
func WithCollectPhoneConfirmation(v bool) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["require_confirmation"] = v }
}

// WithCollectPhoneOnEnterMessage sets the on_enter_message.
func WithCollectPhoneOnEnterMessage(msg string) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["on_enter_message"] = msg }
}

// WithCollectPhoneExtraInstructions sets extra instructions.
func WithCollectPhoneExtraInstructions(inst string) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["extra_instructions"] = inst }
}

// WithCollectPhoneInstructions sets custom instructions.
func WithCollectPhoneInstructions(inst string) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["instructions"] = inst }
}

// WithCollectPhoneTimeout sets the timeout in seconds.
func WithCollectPhoneTimeout(s float64) CollectPhoneOption {
	return func(c *CollectPhone) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectPhone) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_phone", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectPhone) PromptHint() string {
	return fmt.Sprintf("When you need the user's phone number, use the %s tool.", c.config["tool_name"])
}

// CollectName is an agent tool that collects and verifies a person's name
// via a server-side sub-agent. Configurable name parts: first, middle, last.
type CollectName struct {
	config map[string]interface{}
}

// CollectNameOption configures a CollectName tool.
type CollectNameOption func(*CollectName)

// NewCollectName creates a CollectName agent tool.
func NewCollectName(firstName, lastName, middleName, verifySpelling bool, options ...CollectNameOption) *CollectName {
	c := &CollectName{
		config: map[string]interface{}{
			"tool_name":            "collect_name",
			"tool_description":     "Collect the user's name.",
			"first_name":           firstName,
			"last_name":            lastName,
			"middle_name":          middleName,
			"verify_spelling":      verifySpelling,
			"require_confirmation": true,
			"timeout_s":            60.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectNameToolName sets the tool name.
func WithCollectNameToolName(name string) CollectNameOption {
	return func(c *CollectName) { c.config["tool_name"] = name }
}

// WithCollectNameToolDescription sets the tool description.
func WithCollectNameToolDescription(desc string) CollectNameOption {
	return func(c *CollectName) { c.config["tool_description"] = desc }
}

// WithCollectNameConfirmation sets whether confirmation is required.
func WithCollectNameConfirmation(v bool) CollectNameOption {
	return func(c *CollectName) { c.config["require_confirmation"] = v }
}

// WithCollectNameOnEnterMessage sets the on_enter_message.
func WithCollectNameOnEnterMessage(msg string) CollectNameOption {
	return func(c *CollectName) { c.config["on_enter_message"] = msg }
}

// WithCollectNameNameFormat sets the name_format.
func WithCollectNameNameFormat(format string) CollectNameOption {
	return func(c *CollectName) { c.config["name_format"] = format }
}

// WithCollectNameExtraInstructions sets extra instructions.
func WithCollectNameExtraInstructions(inst string) CollectNameOption {
	return func(c *CollectName) { c.config["extra_instructions"] = inst }
}

// WithCollectNameInstructions sets custom instructions.
func WithCollectNameInstructions(inst string) CollectNameOption {
	return func(c *CollectName) { c.config["instructions"] = inst }
}

// WithCollectNameTimeout sets the timeout in seconds.
func WithCollectNameTimeout(s float64) CollectNameOption {
	return func(c *CollectName) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectName) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_name", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectName) PromptHint() string {
	return fmt.Sprintf("When you need the user's name, use the %s tool.", c.config["tool_name"])
}

// CollectDOB is an agent tool that collects and verifies a date of birth
// via a server-side sub-agent. Optionally collects time.
type CollectDOB struct {
	config map[string]interface{}
}

// CollectDOBOption configures a CollectDOB tool.
type CollectDOBOption func(*CollectDOB)

// NewCollectDOB creates a CollectDOB agent tool.
func NewCollectDOB(includeTime bool, options ...CollectDOBOption) *CollectDOB {
	c := &CollectDOB{
		config: map[string]interface{}{
			"tool_name":            "collect_dob",
			"tool_description":     "Collect the user's date of birth.",
			"include_time":         includeTime,
			"require_confirmation": true,
			"timeout_s":            60.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectDOBToolName sets the tool name.
func WithCollectDOBToolName(name string) CollectDOBOption {
	return func(c *CollectDOB) { c.config["tool_name"] = name }
}

// WithCollectDOBToolDescription sets the tool description.
func WithCollectDOBToolDescription(desc string) CollectDOBOption {
	return func(c *CollectDOB) { c.config["tool_description"] = desc }
}

// WithCollectDOBConfirmation sets whether confirmation is required.
func WithCollectDOBConfirmation(v bool) CollectDOBOption {
	return func(c *CollectDOB) { c.config["require_confirmation"] = v }
}

// WithCollectDOBOnEnterMessage sets the on_enter_message.
func WithCollectDOBOnEnterMessage(msg string) CollectDOBOption {
	return func(c *CollectDOB) { c.config["on_enter_message"] = msg }
}

// WithCollectDOBExtraInstructions sets extra instructions.
func WithCollectDOBExtraInstructions(inst string) CollectDOBOption {
	return func(c *CollectDOB) { c.config["extra_instructions"] = inst }
}

// WithCollectDOBInstructions sets custom instructions.
func WithCollectDOBInstructions(inst string) CollectDOBOption {
	return func(c *CollectDOB) { c.config["instructions"] = inst }
}

// WithCollectDOBTimeout sets the timeout in seconds.
func WithCollectDOBTimeout(s float64) CollectDOBOption {
	return func(c *CollectDOB) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectDOB) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_dob", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectDOB) PromptHint() string {
	return fmt.Sprintf("When you need the user's date of birth, use the %s tool.", c.config["tool_name"])
}

// CollectCreditCard is an agent tool that collects credit card details via voice
// using a security-first approach. Uses sequential sub-tasks: cardholder name,
// card number, security code, expiration date.
type CollectCreditCard struct {
	config map[string]interface{}
}

// CollectCreditCardOption configures a CollectCreditCard tool.
type CollectCreditCardOption func(*CollectCreditCard)

// NewCollectCreditCard creates a CollectCreditCard agent tool.
func NewCollectCreditCard(options ...CollectCreditCardOption) *CollectCreditCard {
	c := &CollectCreditCard{
		config: map[string]interface{}{
			"tool_name":            "collect_credit_card",
			"tool_description":     "Collect credit card details from the user.",
			"require_confirmation": true,
			"timeout_s":            120.0,
		},
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}

// WithCollectCreditCardToolName sets the tool name.
func WithCollectCreditCardToolName(name string) CollectCreditCardOption {
	return func(c *CollectCreditCard) { c.config["tool_name"] = name }
}

// WithCollectCreditCardToolDescription sets the tool description.
func WithCollectCreditCardToolDescription(desc string) CollectCreditCardOption {
	return func(c *CollectCreditCard) { c.config["tool_description"] = desc }
}

// WithCollectCreditCardConfirmation sets whether confirmation is required.
func WithCollectCreditCardConfirmation(v bool) CollectCreditCardOption {
	return func(c *CollectCreditCard) { c.config["require_confirmation"] = v }
}

// WithCollectCreditCardOnEnterMessage sets the on_enter_message.
func WithCollectCreditCardOnEnterMessage(msg string) CollectCreditCardOption {
	return func(c *CollectCreditCard) { c.config["on_enter_message"] = msg }
}

// WithCollectCreditCardTimeout sets the timeout in seconds.
func WithCollectCreditCardTimeout(s float64) CollectCreditCardOption {
	return func(c *CollectCreditCard) { c.config["timeout_s"] = s }
}

// Definition returns the agent tool definition for agent creation.
func (c *CollectCreditCard) Definition() map[string]interface{} {
	return map[string]interface{}{"type": "collect_credit_card", "config": c.config}
}

// PromptHint returns a hint for the system prompt.
func (c *CollectCreditCard) PromptHint() string {
	return fmt.Sprintf("When you need the user's credit card, use the %s tool.", c.config["tool_name"])
}
