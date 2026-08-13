package domain

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func EncodeBase62(num int64) string {
	var result string
	if num == 0 {
		result = "a"
		return result
	}
	for num > 0 {
		remainder := num % 62
		result = string(alphabet[remainder]) + result
		num = num / 62
	}
	return result
}
