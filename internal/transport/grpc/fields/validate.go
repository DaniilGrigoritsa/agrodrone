package fields

import "regexp"

func ValidateCadastralNumber(number string) bool {
	re := regexp.MustCompile(`^[0-9]{2}:[0-9]{1,2}:[0-9]{6,7}:[0-9]{1,}$`)
	return re.MatchString(number)
}
