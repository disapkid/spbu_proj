package response

import gen "spbu_proj/internal/generated"

func Error(err error) gen.Error {
	return gen.Error{Message: err.Error()}
}
