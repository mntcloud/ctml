package lexer

import (
	"errors"
	"io"
	"unicode/utf8"

	base "github.com/mntcloud/ctml/internal"
)

// В основном состояния у лексера больше используется для того, чтобы
// создать контекст, например, "hello world [||]" здесь нужно собрать все
// символы в строку без разницы есть ли в них [||] или что еще из основных
// и для разделения что к чему
//
// Возможно я переусложнил, что но задача у лексера собирать символы в слова или
// выкидывать намеки на структуры для парсера (я не знаю какое здесь слов в терминологии)
const (
	DEFAULT base.State = iota
	IN_DOUBLE_QUOTES
	NEWLINE           // Сигнализирует о том, что мы на следующей строке и нам надо считать количество табов или спейсов
	IN_DATA_INSERTION // Когда находимся в `[||]`
)

var ErrNoNewLineBeforeEOF = errors.New("before EOF there must be newline char")

type Lexer struct {
	reader io.Reader
	state  base.State

	next rune
	char rune

	spaceCount int
}

func New(r io.Reader) Lexer {
	return Lexer{reader: r}
}

func (l *Lexer) readRune() (rune, error) {
	var buf []byte

	// NOTE: Я не знаю почему (мб по спеке), но пустой массив он считает
	// 		 корректным для UTF-8, так что здесь проверка на длину
	for !utf8.Valid(buf) || len(buf) == 0 {
		char := make([]byte, 1)

		if _, err := l.reader.Read(char); err == io.EOF {
			return ' ', err
		}

		buf = append(buf, char[0])
	}

	r, _ := utf8.DecodeRune(buf)

	if utf8.RuneError == r {
		return ' ', errors.New("can't decode to utf-8")
	}

	return r, nil
}

// Перепрыгнуть через `l.next`
// т.е. переместить курсор ридера
// на символ дальше и присвоить новое значение `l.next`
// создан для проверок на несколько символов дальше,
// чтобы не занести в обычный текст лишних символов
func (l *Lexer) jumpOverNextRune() error {
	firstJumpErr := l.setNewRuneAndNextToIt()
	secondJumpErr := l.setNewRuneAndNextToIt()

	if firstJumpErr != nil || secondJumpErr != nil {
		return io.EOF
	}

	return nil
}

func (l *Lexer) setNewRuneAndNextToIt() error {
	r, err := l.readRune()

	// возможно EOF
	if err != nil {
		return err
	}

	if l.char == 0 {
		nextRune, _ := l.readRune()

		l.char = r
		l.next = nextRune
	} else {
		l.char = l.next
		l.next = r
	}

	return nil
}

func (l *Lexer) Next() (string, error) {
	var token []rune

	if l.char == 0 {
		l.setNewRuneAndNextToIt()
	}

	for {
		switch l.state {
		case DEFAULT:
			if (l.char == ' ' ||
				l.char == '\n' ||
				l.char == ':' ||
				l.char == '\r' ||
				l.char == '>') && token != nil {
				return string(token), nil
			}

			switch l.char {
			case '\\':
				if err := l.setNewRuneAndNextToIt(); err != nil {
					return "", err
				}

				token = append(token, l.char)
			case '[':
				if l.next == '|' {
					l.state = IN_DATA_INSERTION

					return "<START_INS>", l.jumpOverNextRune()
				}

				token = append(token, l.char)
			case '"':
				l.state = IN_DOUBLE_QUOTES
			case '<':
				if l.next == '!' {

					return "<TEMPLATE>", l.jumpOverNextRune()
				}

				return "<EL>", l.setNewRuneAndNextToIt()
			case '>':
				return "<EL_EMPTY_CLOSE>", l.setNewRuneAndNextToIt()
			case ':':
				return "<DECL>", l.setNewRuneAndNextToIt()
			case '\r':
				// because of pair \r\n in unix
				l.state = NEWLINE

				return "<NL>", l.jumpOverNextRune()
			case '\n':
				l.state = NEWLINE
				return "<NL>", l.setNewRuneAndNextToIt()
			default:
				if l.char != ' ' && l.char != '\t' {
					token = append(token, l.char)
				}
			}
		case NEWLINE:
			if l.char == ' ' {
				l.spaceCount++

				if l.spaceCount == 4 {
					l.spaceCount = 0
					return "<IDENT>", l.setNewRuneAndNextToIt()
				}
			}

			if l.char == '\t' {
				l.spaceCount = 0
				return "<IDENT>", l.setNewRuneAndNextToIt()
			}

			if l.char != '\t' && l.char != ' ' {
				l.state = DEFAULT
				continue
			}
		case IN_DATA_INSERTION:
			if (l.char == ' ' ||
				(l.char == '|' && l.next == ']') ||
				l.char == '[' ||
				(l.char == '=' && l.next == '=') ||
				l.char == '"') && token != nil {
				return string(token), nil
			}

			if l.char == '|' && l.next == ']' {
				l.state = DEFAULT
				return "<END_INS>", l.jumpOverNextRune()
			}

			if l.char == '=' && l.next == '=' {
				return "<EQ>", l.jumpOverNextRune()
			}

			if l.char == '[' || l.char == ']' {
				return "<KEY>", l.setNewRuneAndNextToIt()
			}

			if l.char == '"' {
				l.setNewRuneAndNextToIt() // не добавляй новый символ пропускай
				continue
			}

			if l.char != ' ' {
				token = append(token, l.char)
			}

		case IN_DOUBLE_QUOTES:
			if l.char == '"' {
				l.state = DEFAULT

				return string(token), l.setNewRuneAndNextToIt()
			}

			token = append(token, l.char)
		}

		if err := l.setNewRuneAndNextToIt(); err != nil {
			if l.next != '\n' {
				return "", ErrNoNewLineBeforeEOF
			}

			return string(token), err
		}
	}

}
