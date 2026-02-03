package main

import "testing"

func TestGetH1FromHTMLBasic(t *testing.T) {
	inputBody := "<html><body><h1>Test Title</h1></body></html>"
	actual := getH1FromHTML(inputBody)
	expected := "Test Title"

	if actual != expected {
		t.Errorf("Expected: %q, Got: %q", expected, actual)
	}
}

func TestGetFirstParagraph(t *testing.T) {
	inputBody := "<html><body><p>First Paragraph</p></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "First Paragraph"

	if actual != expected {
		t.Errorf("Expected: %q, Got: %q", expected, actual)
	}
}

func TestGetFirstParagraphInMain(t *testing.T) {
	inputBody := "<html><body><main><p>First paragraph in main</p></main></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "First paragraph in main"

	if actual != expected {
		t.Errorf("Expected: %q, Got: %q", expected, actual)
	}
}

func TestGetInnerParagraph(t *testing.T) {
	inputBody := "<html><body><p>Outer paragraph</p><main><p>First paragraph in main</p></main></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "First paragraph in main"

	if actual != expected {
		t.Errorf("Expected: %q, Got: %q", expected, actual)
	}
}

func TestGetFirstParagraphWithoutMain(t *testing.T) {
	inputBody := "<html><body><p>First paragraph</p><p>Second paragraph</p></body></html>"
	actual := getFirstParagraphFromHTML(inputBody)
	expected := "First paragraph"

	if actual != expected {
		t.Errorf("Expected: %q, Got: %q", expected, actual)
	}
}