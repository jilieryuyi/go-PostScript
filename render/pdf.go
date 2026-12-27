			continue
		}
		if value == '>' {
			index++
			if index < len(content) && content[index] == '>' {
				index++
			}
			continue
		}
		tokenStart := index
		if value == '/' {
			index++
			for index < len(content) && !isWhiteSpace(content[index]) && !isDelimiter(content[index]) {
				index++
			}
		} else {
			for index < len(content) && !isWhiteSpace(content[index]) && !isDelimiter(content[index]) {
				index++
			}
		}
		if tokenStart < index {
			if value == '/' {
				decoded, valid := decodePDFName(content[tokenStart+1 : index])
				if valid {
					tokens = append(tokens, "/"+string(decoded))
				} else {
					// Preserve malformed spelling so resource validators reject
					// it rather than silently interpreting it as another name.
					tokens = append(tokens, string(content[tokenStart:index]))
				}
			} else {
				tokens = append(tokens, string(content[tokenStart:index]))
			}
		} else {
			index++
		}
	}