package translator

type Translator interface {
	Translate(text, targetLang string) (string, error)
	Name() string
}
