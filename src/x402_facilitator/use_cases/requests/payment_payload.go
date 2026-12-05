package requests

type ResourceInfo struct {
	Url         string `json:"url"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// Eip3009Authorization mirrors EIP-3009 TransferWithAuthorization; Nonce is 0x-hex 32 bytes, the rest decimal strings.
type Eip3009Authorization struct {
	From        string `json:"from"`
	To          string `json:"to"`
	Value       string `json:"value"`
	ValidAfter  string `json:"validAfter"`
	ValidBefore string `json:"validBefore"`
	Nonce       string `json:"nonce"`
}

type Permit2TokenPermissions struct {
	Token  string `json:"token"`
	Amount string `json:"amount"`
}

// Permit2Witness binds the recipient and the earliest settlement time into the payer's signature.
type Permit2Witness struct {
	To         string `json:"to"`
	ValidAfter string `json:"validAfter"`
}

// Permit2Authorization mirrors Permit2's PermitWitnessTransferFrom; Nonce and Deadline are decimal strings.
type Permit2Authorization struct {
	Permitted Permit2TokenPermissions `json:"permitted"`
	From      string                  `json:"from"`
	Spender   string                  `json:"spender"`
	Nonce     string                  `json:"nonce"`
	Deadline  string                  `json:"deadline"`
	Witness   Permit2Witness          `json:"witness"`
}

// ExactEvmPayload carries one signed authorization, the one its asset transfer method uses.
type ExactEvmPayload struct {
	Signature            string                `json:"signature"`
	Eip3009Authorization *Eip3009Authorization `json:"authorization,omitempty"`
	Permit2Authorization *Permit2Authorization `json:"permit2Authorization,omitempty"`
}

// PaymentPayload is the signed payment; Accepted names the requirements the payer chose.
type PaymentPayload struct {
	X402Version int                  `json:"x402Version"`
	Resource    *ResourceInfo        `json:"resource,omitempty"`
	Accepted    *PaymentRequirements `json:"accepted"`
	Payload     ExactEvmPayload      `json:"payload"`
	// Extensions are the x402 v2 protocol extensions the payer echoed; none is processed yet.
	Extensions map[string]any `json:"extensions,omitempty"`
}
