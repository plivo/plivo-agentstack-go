package voice

import (
	"testing"
)

// ---------------------------------------------------------------------------
// EndCall
// ---------------------------------------------------------------------------

func TestNewEndCallDefault(t *testing.T) {
	ec := NewEndCall("")
	if ec.GoodbyeMessage != "Thank you for calling. Goodbye!" {
		t.Errorf("expected default goodbye message, got %q", ec.GoodbyeMessage)
	}
}

func TestNewEndCallCustomMessage(t *testing.T) {
	ec := NewEndCall("See ya!")
	if ec.GoodbyeMessage != "See ya!" {
		t.Errorf("expected 'See ya!', got %q", ec.GoodbyeMessage)
	}
}

func TestEndCallMatchTrue(t *testing.T) {
	ec := NewEndCall("")
	event := &ToolCall{Name: "end_call"}
	if !ec.Match(event) {
		t.Error("expected Match to return true for end_call")
	}
}

func TestEndCallMatchFalse(t *testing.T) {
	ec := NewEndCall("")
	event := &ToolCall{Name: "something_else"}
	if ec.Match(event) {
		t.Error("expected Match to return false for something_else")
	}
}

func TestEndCallToolSchema(t *testing.T) {
	ec := NewEndCall("")
	if ec.Tool["name"] != "end_call" {
		t.Errorf("expected tool name end_call, got %v", ec.Tool["name"])
	}
	params, ok := ec.Tool["parameters"].(map[string]interface{})
	if !ok {
		t.Fatal("expected parameters to be a map")
	}
	props, ok := params["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("expected properties to be a map")
	}
	if _, ok := props["reason"]; !ok {
		t.Error("expected reason property in schema")
	}
}

// ---------------------------------------------------------------------------
// SendDtmfTool
// ---------------------------------------------------------------------------

func TestNewSendDtmfTool(t *testing.T) {
	dt := NewSendDtmfTool()
	if dt.Tool["name"] != "send_dtmf" {
		t.Errorf("expected tool name send_dtmf, got %v", dt.Tool["name"])
	}
	if dt.Instructions == "" {
		t.Error("expected non-empty instructions")
	}
}

func TestSendDtmfToolMatchTrue(t *testing.T) {
	dt := NewSendDtmfTool()
	event := &ToolCall{Name: "send_dtmf"}
	if !dt.Match(event) {
		t.Error("expected Match to return true for send_dtmf")
	}
}

func TestSendDtmfToolMatchFalse(t *testing.T) {
	dt := NewSendDtmfTool()
	event := &ToolCall{Name: "end_call"}
	if dt.Match(event) {
		t.Error("expected Match to return false for end_call")
	}
}

func TestSendDtmfToolSchema(t *testing.T) {
	dt := NewSendDtmfTool()
	params, ok := dt.Tool["parameters"].(map[string]interface{})
	if !ok {
		t.Fatal("expected parameters to be a map")
	}
	required, ok := params["required"].([]string)
	if !ok {
		t.Fatal("expected required to be a string slice")
	}
	if len(required) != 1 || required[0] != "digits" {
		t.Errorf("expected required=[digits], got %v", required)
	}
}

// ---------------------------------------------------------------------------
// WarmTransfer
// ---------------------------------------------------------------------------

func TestNewWarmTransferDefaults(t *testing.T) {
	wt := NewWarmTransfer("+18005551234")
	if wt.ToolName != "transfer_to_human" {
		t.Errorf("expected default tool name transfer_to_human, got %q", wt.ToolName)
	}
	if wt.HoldMessage != "Let me connect you with a specialist. One moment please." {
		t.Errorf("unexpected hold message: %q", wt.HoldMessage)
	}
	if wt.DialMode != "parallel" {
		t.Errorf("expected dial mode parallel, got %q", wt.DialMode)
	}
	if wt.Timeout != 30 {
		t.Errorf("expected timeout 30, got %d", wt.Timeout)
	}
	if len(wt.Destination) != 1 || wt.Destination[0] != "+18005551234" {
		t.Errorf("expected destination [+18005551234], got %v", wt.Destination)
	}
}

func TestNewWarmTransferWithOptions(t *testing.T) {
	wt := NewWarmTransfer("+18005551234",
		WithHoldMessage("Please hold."),
		WithDialMode("sequential"),
		WithTimeout(60),
		WithToolName("connect_agent"),
	)
	if wt.HoldMessage != "Please hold." {
		t.Errorf("expected 'Please hold.', got %q", wt.HoldMessage)
	}
	if wt.DialMode != "sequential" {
		t.Errorf("expected sequential, got %q", wt.DialMode)
	}
	if wt.Timeout != 60 {
		t.Errorf("expected timeout 60, got %d", wt.Timeout)
	}
	if wt.ToolName != "connect_agent" {
		t.Errorf("expected tool name connect_agent, got %q", wt.ToolName)
	}
	if wt.Tool["name"] != "connect_agent" {
		t.Errorf("expected tool schema name connect_agent, got %v", wt.Tool["name"])
	}
}

func TestWarmTransferMatchDefault(t *testing.T) {
	wt := NewWarmTransfer("+18005551234")
	event := &ToolCall{Name: "transfer_to_human"}
	if !wt.Match(event) {
		t.Error("expected Match to return true for transfer_to_human")
	}
}

func TestWarmTransferMatchCustomName(t *testing.T) {
	wt := NewWarmTransfer("+18005551234", WithToolName("connect_agent"))
	eventMatch := &ToolCall{Name: "connect_agent"}
	eventNoMatch := &ToolCall{Name: "transfer_to_human"}
	if !wt.Match(eventMatch) {
		t.Error("expected Match to return true for connect_agent")
	}
	if wt.Match(eventNoMatch) {
		t.Error("expected Match to return false for transfer_to_human")
	}
}

// ---------------------------------------------------------------------------
// CollectEmail
// ---------------------------------------------------------------------------

func TestCollectEmailDefaults(t *testing.T) {
	ce := NewCollectEmail()
	def := ce.Definition()
	if def["type"] != "collect_email" {
		t.Errorf("expected type collect_email, got %v", def["type"])
	}
	config, ok := def["config"].(map[string]interface{})
	if !ok {
		t.Fatal("expected config to be a map")
	}
	if config["tool_name"] != "collect_email" {
		t.Errorf("expected tool_name collect_email, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != true {
		t.Errorf("expected require_confirmation true, got %v", config["require_confirmation"])
	}
	if config["timeout_s"] != 60.0 {
		t.Errorf("expected timeout_s 60, got %v", config["timeout_s"])
	}
}

func TestCollectEmailWithOptions(t *testing.T) {
	ce := NewCollectEmail(
		WithCollectEmailToolName("get_email"),
		WithCollectEmailToolDescription("Get email"),
		WithCollectEmailConfirmation(false),
		WithCollectEmailOnEnterMessage("Email please."),
		WithCollectEmailInstructions("custom instructions"),
		WithCollectEmailTimeout(90),
	)
	config := ce.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "get_email" {
		t.Errorf("expected tool_name get_email, got %v", config["tool_name"])
	}
	if config["tool_description"] != "Get email" {
		t.Errorf("expected tool_description 'Get email', got %v", config["tool_description"])
	}
	if config["require_confirmation"] != false {
		t.Errorf("expected require_confirmation false, got %v", config["require_confirmation"])
	}
	if config["on_enter_message"] != "Email please." {
		t.Errorf("expected on_enter_message 'Email please.', got %v", config["on_enter_message"])
	}
	if config["instructions"] != "custom instructions" {
		t.Errorf("expected instructions 'custom instructions', got %v", config["instructions"])
	}
	if config["timeout_s"] != 90.0 {
		t.Errorf("expected timeout_s 90, got %v", config["timeout_s"])
	}
}

func TestCollectEmailDefinitionType(t *testing.T) {
	ce := NewCollectEmail()
	def := ce.Definition()
	if def["type"] != "collect_email" {
		t.Errorf("expected type collect_email, got %v", def["type"])
	}
	if _, ok := def["config"].(map[string]interface{}); !ok {
		t.Error("expected config to be a map")
	}
}

func TestCollectEmailPromptHint(t *testing.T) {
	ce := NewCollectEmail()
	hint := ce.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

// ---------------------------------------------------------------------------
// CollectAddress
// ---------------------------------------------------------------------------

func TestCollectAddressDefaults(t *testing.T) {
	ca := NewCollectAddress()
	def := ca.Definition()
	if def["type"] != "collect_address" {
		t.Errorf("expected type collect_address, got %v", def["type"])
	}
	config := def["config"].(map[string]interface{})
	if config["tool_name"] != "collect_address" {
		t.Errorf("expected tool_name collect_address, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != true {
		t.Errorf("expected require_confirmation true, got %v", config["require_confirmation"])
	}
	if config["timeout_s"] != 60.0 {
		t.Errorf("expected timeout_s 60, got %v", config["timeout_s"])
	}
}

func TestCollectAddressWithOptions(t *testing.T) {
	ca := NewCollectAddress(
		WithCollectAddressToolName("get_address"),
		WithCollectAddressToolDescription("Get address"),
		WithCollectAddressConfirmation(false),
		WithCollectAddressOnEnterMessage("Address please."),
		WithCollectAddressInstructions("custom instructions"),
		WithCollectAddressTimeout(120),
	)
	config := ca.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "get_address" {
		t.Errorf("expected tool_name get_address, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != false {
		t.Errorf("expected require_confirmation false, got %v", config["require_confirmation"])
	}
	if config["timeout_s"] != 120.0 {
		t.Errorf("expected timeout_s 120, got %v", config["timeout_s"])
	}
}

func TestCollectAddressDefinitionType(t *testing.T) {
	ca := NewCollectAddress()
	def := ca.Definition()
	if def["type"] != "collect_address" {
		t.Errorf("expected type collect_address, got %v", def["type"])
	}
}

func TestCollectAddressPromptHint(t *testing.T) {
	ca := NewCollectAddress()
	hint := ca.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

// ---------------------------------------------------------------------------
// CollectDigits
// ---------------------------------------------------------------------------

func TestCollectDigitsWithNumDigitsAndLabel(t *testing.T) {
	cd := NewCollectDigits(4, "PIN")
	config := cd.Definition()["config"].(map[string]interface{})
	if config["num_digits"] != 4 {
		t.Errorf("expected num_digits 4, got %v", config["num_digits"])
	}
	if config["label"] != "PIN" {
		t.Errorf("expected label PIN, got %v", config["label"])
	}
	if config["tool_name"] != "collect_digits" {
		t.Errorf("expected tool_name collect_digits, got %v", config["tool_name"])
	}
}

func TestCollectDigitsDefaultLabel(t *testing.T) {
	cd := NewCollectDigits(6, "")
	config := cd.Definition()["config"].(map[string]interface{})
	if config["label"] != "digits" {
		t.Errorf("expected default label 'digits', got %v", config["label"])
	}
}

func TestCollectDigitsDefinitionType(t *testing.T) {
	cd := NewCollectDigits(4, "PIN")
	def := cd.Definition()
	if def["type"] != "collect_digits" {
		t.Errorf("expected type collect_digits, got %v", def["type"])
	}
}

func TestCollectDigitsPromptHint(t *testing.T) {
	cd := NewCollectDigits(4, "PIN")
	hint := cd.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

// ---------------------------------------------------------------------------
// CollectPhone
// ---------------------------------------------------------------------------

func TestCollectPhoneDefaults(t *testing.T) {
	cp := NewCollectPhone()
	config := cp.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "collect_phone" {
		t.Errorf("expected tool_name collect_phone, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != true {
		t.Errorf("expected require_confirmation true, got %v", config["require_confirmation"])
	}
	if config["timeout_s"] != 60.0 {
		t.Errorf("expected timeout_s 60, got %v", config["timeout_s"])
	}
}

func TestCollectPhoneWithOptions(t *testing.T) {
	cp := NewCollectPhone(
		WithCollectPhoneToolName("get_phone"),
		WithCollectPhoneToolDescription("Get phone"),
		WithCollectPhoneConfirmation(false),
		WithCollectPhoneOnEnterMessage("Phone please."),
		WithCollectPhoneExtraInstructions("extra"),
		WithCollectPhoneInstructions("custom"),
		WithCollectPhoneTimeout(90),
	)
	config := cp.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "get_phone" {
		t.Errorf("expected tool_name get_phone, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != false {
		t.Errorf("expected require_confirmation false, got %v", config["require_confirmation"])
	}
	if config["extra_instructions"] != "extra" {
		t.Errorf("expected extra_instructions 'extra', got %v", config["extra_instructions"])
	}
	if config["timeout_s"] != 90.0 {
		t.Errorf("expected timeout_s 90, got %v", config["timeout_s"])
	}
}

func TestCollectPhoneDefinitionType(t *testing.T) {
	cp := NewCollectPhone()
	def := cp.Definition()
	if def["type"] != "collect_phone" {
		t.Errorf("expected type collect_phone, got %v", def["type"])
	}
}

func TestCollectPhonePromptHint(t *testing.T) {
	cp := NewCollectPhone()
	hint := cp.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

// ---------------------------------------------------------------------------
// CollectName
// ---------------------------------------------------------------------------

func TestCollectNameConfig(t *testing.T) {
	cn := NewCollectName(true, true, false, false)
	config := cn.Definition()["config"].(map[string]interface{})
	if config["first_name"] != true {
		t.Errorf("expected first_name true, got %v", config["first_name"])
	}
	if config["last_name"] != true {
		t.Errorf("expected last_name true, got %v", config["last_name"])
	}
	if config["middle_name"] != false {
		t.Errorf("expected middle_name false, got %v", config["middle_name"])
	}
	if config["verify_spelling"] != false {
		t.Errorf("expected verify_spelling false, got %v", config["verify_spelling"])
	}
	if config["tool_name"] != "collect_name" {
		t.Errorf("expected tool_name collect_name, got %v", config["tool_name"])
	}
}

func TestCollectNameDefinitionType(t *testing.T) {
	cn := NewCollectName(true, false, false, false)
	def := cn.Definition()
	if def["type"] != "collect_name" {
		t.Errorf("expected type collect_name, got %v", def["type"])
	}
}

func TestCollectNamePromptHint(t *testing.T) {
	cn := NewCollectName(true, false, false, false)
	hint := cn.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

func TestCollectNameWithOptions(t *testing.T) {
	cn := NewCollectName(true, true, true, true,
		WithCollectNameToolName("get_name"),
		WithCollectNameNameFormat("first_last"),
		WithCollectNameConfirmation(false),
		WithCollectNameTimeout(120),
	)
	config := cn.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "get_name" {
		t.Errorf("expected tool_name get_name, got %v", config["tool_name"])
	}
	if config["name_format"] != "first_last" {
		t.Errorf("expected name_format first_last, got %v", config["name_format"])
	}
	if config["require_confirmation"] != false {
		t.Errorf("expected require_confirmation false, got %v", config["require_confirmation"])
	}
}

// ---------------------------------------------------------------------------
// CollectDOB
// ---------------------------------------------------------------------------

func TestCollectDOBConfig(t *testing.T) {
	cd := NewCollectDOB(false)
	config := cd.Definition()["config"].(map[string]interface{})
	if config["include_time"] != false {
		t.Errorf("expected include_time false, got %v", config["include_time"])
	}
	if config["tool_name"] != "collect_dob" {
		t.Errorf("expected tool_name collect_dob, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != true {
		t.Errorf("expected require_confirmation true, got %v", config["require_confirmation"])
	}
	if config["timeout_s"] != 60.0 {
		t.Errorf("expected timeout_s 60, got %v", config["timeout_s"])
	}
}

func TestCollectDOBWithIncludeTime(t *testing.T) {
	cd := NewCollectDOB(true)
	config := cd.Definition()["config"].(map[string]interface{})
	if config["include_time"] != true {
		t.Errorf("expected include_time true, got %v", config["include_time"])
	}
}

func TestCollectDOBDefinitionType(t *testing.T) {
	cd := NewCollectDOB(false)
	def := cd.Definition()
	if def["type"] != "collect_dob" {
		t.Errorf("expected type collect_dob, got %v", def["type"])
	}
}

func TestCollectDOBPromptHint(t *testing.T) {
	cd := NewCollectDOB(false)
	hint := cd.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

// ---------------------------------------------------------------------------
// CollectCreditCard
// ---------------------------------------------------------------------------

func TestCollectCreditCardDefaults(t *testing.T) {
	cc := NewCollectCreditCard()
	config := cc.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "collect_credit_card" {
		t.Errorf("expected tool_name collect_credit_card, got %v", config["tool_name"])
	}
	if config["require_confirmation"] != true {
		t.Errorf("expected require_confirmation true, got %v", config["require_confirmation"])
	}
	if config["timeout_s"] != 120.0 {
		t.Errorf("expected timeout_s 120, got %v", config["timeout_s"])
	}
}

func TestCollectCreditCardDefinitionType(t *testing.T) {
	cc := NewCollectCreditCard()
	def := cc.Definition()
	if def["type"] != "collect_credit_card" {
		t.Errorf("expected type collect_credit_card, got %v", def["type"])
	}
}

func TestCollectCreditCardPromptHint(t *testing.T) {
	cc := NewCollectCreditCard()
	hint := cc.PromptHint()
	if hint == "" {
		t.Error("expected non-empty prompt hint")
	}
}

func TestCollectCreditCardWithOptions(t *testing.T) {
	cc := NewCollectCreditCard(
		WithCollectCreditCardToolName("pay"),
		WithCollectCreditCardToolDescription("Pay now"),
		WithCollectCreditCardConfirmation(false),
		WithCollectCreditCardOnEnterMessage("Card please."),
		WithCollectCreditCardTimeout(180),
	)
	config := cc.Definition()["config"].(map[string]interface{})
	if config["tool_name"] != "pay" {
		t.Errorf("expected tool_name pay, got %v", config["tool_name"])
	}
	if config["tool_description"] != "Pay now" {
		t.Errorf("expected tool_description 'Pay now', got %v", config["tool_description"])
	}
	if config["require_confirmation"] != false {
		t.Errorf("expected require_confirmation false, got %v", config["require_confirmation"])
	}
	if config["on_enter_message"] != "Card please." {
		t.Errorf("expected on_enter_message 'Card please.', got %v", config["on_enter_message"])
	}
	if config["timeout_s"] != 180.0 {
		t.Errorf("expected timeout_s 180, got %v", config["timeout_s"])
	}
}
