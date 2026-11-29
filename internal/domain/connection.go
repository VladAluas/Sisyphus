package domain

type SecretRef struct {
	Name string
	Path string
}

type Connection struct {
	ID       string
	Type     string
	EndPoint string
	Secret   SecretRef
}
