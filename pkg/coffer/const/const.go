package cofferconst

// Shibboleth values prove that a configured locker can both seal and open the
// constant pair (namespace, plaintext) stored on every coffer_keys row.
//
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
//
// Changing them will break coffer startup verification for existing key rows.
const (
	ShibbolethNS    = "_endeavor_coffer_shibboleth_namespace-72386cc"
	ShibbolethPlain = "shibboleth_plaintext-72386cc"
)
