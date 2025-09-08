package lexer

import (
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestLexer(t *testing.T) {
	template := `<body:
	<header:
		<button: content
		<button: content
	<main:
		<h1: content
		<h2: content 
		<p:
			content
	`

	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "<DECL>", "content", "<NL>",
		"<IDENT>", "<EL>", "main", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h2", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "content", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerReader(t *testing.T) {
	template := `<body:
    <header:
        <button: Accueil
        <button: Páginas
        <button: Über uns
    <main:
        <h1: Bonjour
        <p:
			こんにちは、世界！これは日本語の長いテキストです。ひらがな、カタカナ、漢字を使ってUnicodeのサポートをテストします。 
            春の桜が満開の季節、公園を散歩するのはとても気持ちがいいですね。花びらが舞う様子は詩的です。 
            夏の暑い日は、海で泳いでリフレッシュしましょう。波の音が心地よいです。 
            秋の紅葉が美しい山道をハイキングするのは、冒険のようです。落ち葉の絨毯を踏む感触が楽しい。 
            冬の雪景色は幻想的で、雪だるまを作ったり、スキーを楽しんだりします。 
            東京の賑やかな街並み、渋谷のスクランブル交差点はいつも人で溢れています。 
            京都の古い寺院は歴史を感じさせ、禅の庭園で瞑想するのは心を落ち着かせます。 
            食べ物について：寿司はおいしく、新鮮な魚介類が最高です。おにぎりやラーメンも日常の定番。 
            天ぷらはサクサクで、緑茶と一緒に味わうのがおすすめです。 
            文化の話：アニメやマンガは世界的に人気で、スタジオジブリの作品は特に感動的。 
            歌舞伎や能などの伝統芸能も、独特の美しさがあります。 
            教育システムは厳しく、勉強熱心な生徒が多いです。大学入試は大きなイベント。 
            技術革新：ロボットやAIの分野で日本は先進的で、未来をリードしています。 
            旅行の魅力：富士山の登山は挑戦的で、頂上からの眺めは息をのむほど。 
            沖縄のビーチはエメラルドグリーンで、リラックスにぴったり。 
            北海道の新鮮な海産物、ジンギスカンやラーメンが絶品です。 
            文学：村上春樹の小説は現代的で、読書好きにはたまらない。 
            川端康成のノーベル賞作品も、繊細な表現が素晴らしい。 
            スポーツ：相撲は力強い、大相撲の土俵は伝統の象徴。 
            野球やサッカーのプロリーグも熱狂的ファンを集めています。 
            ファッション：原宿のストリートファッションは個性的で、若者の創造性を刺激。 
            伝統的な着物は祭りで美しく着飾ります。 
            環境問題：地震や台風が多いですが、防災技術が進んでいます。 
            持続可能なエネルギーへの取り組みも積極的です。 
            家族の絆：お正月の家族団欒は温かく、おせち料理が並びます。 
            お盆の帰省も大切な習慣です。 
    <footer
        hecho por alguien `

	lex := New(strings.NewReader(template))

	for _, actual_r := range template {
		r, err := lex.readRune()

		if err != nil {
			t.Fatal(err.Error())
		}

		if r != actual_r {
			t.Fatalf("%q doesn't match %q", r, actual_r)
		}
	}

}

func TestLexerWithAttr(t *testing.T) {
	template := `<body:
	<header:
		<button =active false: content
		<button =active true: content
	<main:
		<h1 .class: content
		<h2 .class: content 
		<p:
			content
	`
	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "=active", "false", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "=active", "true", "<DECL>", "content", "<NL>",
		"<IDENT>", "<EL>", "main", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", ".class", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h2", ".class", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "content", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerWithAttrValueInDoubleQuotes(t *testing.T) {
	template := `<body:
	<header:
		<button =active "falsy false": content
		<button =active true: content
	`
	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "=active", "falsy false", "<DECL>", "content", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "=active", "true", "<DECL>", "content", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerWithUnicode(t *testing.T) {
	template := `<body:
	<header:
		<button =active false: контент
		<button =active true: контент
	<main:
		<h1 .class: контент
		<h2 .class: контент 
		<p:
			контент
	`
	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "=active", "false", "<DECL>", "контент", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "=active", "true", "<DECL>", "контент", "<NL>",
		"<IDENT>", "<EL>", "main", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", ".class", "<DECL>", "контент", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h2", ".class", "<DECL>", "контент", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "контент", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerWithTemplatesDeclaration(t *testing.T) {
	template := `<body:
	<header:
		<!for =items [|navigation|]:
			<button =active [|item["is_active"]|]:
				<!if [|title == item["name"]|]:
					<div .green-color>
				[|item["data"]|]	
	<main:
		<h1 .class: контент
		<h2 .class: контент 
		<p:
			контент
	`
	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<TEMPLATE>", "for", "=items", "<START_INS>", "navigation", "<END_INS>", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "<EL>", "button", "=active", "<START_INS>", "item", "<KEY>", "is_active", "<KEY>", "<END_INS>", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "<IDENT>", "<TEMPLATE>", "if", "<START_INS>", "title", "<EQ>", "item", "<KEY>", "name", "<KEY>", "<END_INS>", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "<IDENT>", "<IDENT>", "<EL>", "div", ".green-color", "<EL_EMPTY_CLOSE>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "<IDENT>", "<START_INS>", "item", "<KEY>", "data", "<KEY>", "<END_INS>", "<NL>",
		"<IDENT>", "<EL>", "main", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", ".class", "<DECL>", "контент", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h2", ".class", "<DECL>", "контент", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "контент", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerWithSpaceIdentation(t *testing.T) {
	template := `<body:
    <header:
        <h1: Hello, world!
        <p:
            pam
	`

	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", "<DECL>", "Hello,", "world!", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "pam", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatalf("got error: %s", err)
	}
}

func TestLexerCheckForNewLineCharacterBeforeEOF(t *testing.T) {
	template := `<body:
    <header:
        <h1: Hello, world!
        <p:
            pam `

	if err := procedure(strings.NewReader(template), []string{}); err != nil {
		if err.Error() != "before EOF there must be newline char" {
			t.Fatalf("got error: %s", err)
		}
	}

	template2 := `<body:
    <header:
        <h1: Hello, world!
        <p:
            pam`

	if err := procedure(strings.NewReader(template2), []string{}); err != nil {
		if err.Error() != "before EOF there must be newline char" {
			t.Fatalf("got error: %s", err)
		}
	}
}

func TestLexerWithMultilineAttributesAndClasses(t *testing.T) {
	template := `<body:
    <header:
        <h1: Hello, world!	
		<p .class-1 .class-2 .class-3
		=id proton =data-sum "cool text":
			Lorem ipsum dolor sit amet consectetur adipisicing elit.
			Accusantium quas nisi ipsum maxime ratione, quis sit ducimus
			eaque, possimus laboriosam, veritatis ullam autem veniam?
			Quo eaque fugit ut reprehenderit optio!
	`

	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", "<DECL>", "Hello,", "world!", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", ".class-1", ".class-2", ".class-3", "<NL>",
		"<IDENT>", "<IDENT>", "=id", "proton", "=data-sum", "cool text", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "Lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipisicing", "elit.", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "Accusantium", "quas", "nisi", "ipsum", "maxime", "ratione,", "quis", "sit", "ducimus", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "eaque,", "possimus", "laboriosam,", "veritatis", "ullam", "autem", "veniam?", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "Quo", "eaque", "fugit", "ut", "reprehenderit", "optio!", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatalf("got error: %s", err)
	}
}

func TestLexerWithEscapes(t *testing.T) {
	template := `<body:
	\:example
	`
	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", ":example", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatalf("got error: %s", err)
	}
}
func TestLexerTwoWordsInRow(t *testing.T) {
	template := `<body:
	<someElement =attr "hello, world": lorem ipsum
	`
	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "someElement", "=attr", "hello, world", "<DECL>", "lorem", "ipsum", "<NL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatalf("got error: %s", err)
	}
}

func TestLexerIdentation(t *testing.T) {
	template := `<body:
    <header:
        <button: Home
        <button: Pages
        <button: About us
    <main:
        <h1: Lorem
        <p:
			Lorem ipsum dolor sit amet consectetur adipisicing elit. 
            Accusantium quas nisi ipsum maxime ratione, quis sit ducimus 
            eaque, possimus laboriosam, veritatis ullam autem veniam? 
            Quo eaque fugit ut reprehenderit optio!
    <footer:
        made by someone
`

	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "header", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "<DECL>", "Home", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "<DECL>", "Pages", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "button", "<DECL>", "About", "us", "<NL>",
		"<IDENT>", "<EL>", "main", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "h1", "<DECL>", "Lorem", "<NL>",
		"<IDENT>", "<IDENT>", "<EL>", "p", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "Lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipisicing", "elit.", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "Accusantium", "quas", "nisi", "ipsum", "maxime", "ratione,", "quis", "sit", "ducimus", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "eaque,", "possimus", "laboriosam,", "veritatis", "ullam", "autem", "veniam?", "<NL>",
		"<IDENT>", "<IDENT>", "<IDENT>", "Quo", "eaque", "fugit", "ut", "reprehenderit", "optio!", "<NL>",
		"<IDENT>", "<EL>", "footer", "<DECL>", "<NL>",
		"<IDENT>", "<IDENT>", "made", "by", "someone",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatalf("got error: %s", err)
	}
}

func TestLexerClosingElements(t *testing.T) {
	template := `<body:
	<div >
	<footer: content
`

	shouldBe := []string{
		"<EL>", "body", "<DECL>", "<NL>",
		"<IDENT>", "<EL>", "div", "<EL_EMPTY_CLOSE>", "<NL>",
		"<IDENT>", "<EL>", "footer", "<DECL>", "content",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerEmptyInsertion(t *testing.T) {
	template := `[||]
`
	shouldBe := []string{
		"<START_INS>", "<END_INS>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func TestLexerDoubleEqualsInInsertion(t *testing.T) {
	template := `<div [|a==b|]:
`

	shouldBe := []string{
		"<EL>", "div", "<START_INS>", "a", "<EQ>", "b", "<END_INS>", "<DECL>",
	}

	if err := procedure(strings.NewReader(template), shouldBe); err != nil {
		t.Fatal(err.Error())
	}
}

func procedure(doc io.Reader, shouldBe []string) error {
	lex := New(doc)

	var temp string

	res := []string{}
	for {
		tok, err := lex.Next()

		if err == io.EOF {
			res = append(res, tok)
			break
		}

		if err != nil {
			return err
		}

		if temp != "" {
			res = append(res, temp+tok)
			temp = ""
		} else {
			res = append(res, tok)
		}
	}

	for i, v := range shouldBe {
		if v != res[i] {
			return fmt.Errorf("got: %s, should be: %s; pos: %d", res[i], v, i)
		}
	}

	return nil
}
