package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	inputURL := "https://blog.boot.dev"
	inputBody := `
		<html>
			<body>
				<h1>Test Title</h1>
				<main>
					<p>First Paragraph</p>
					<a href="/link/one">
						<span>Boot.dev</span>
					</a>
					<img src="/image1.jpg" alt="Image 1">
				</main>
			</body>
		</html>
	`

	actual := extractPageData(inputBody, inputURL)


	expected := PageData{
		URL: "https://blog.boot.dev",
		H1: "Test Title",
		FirstParagraph: "First Paragraph",
		OutgoingLinks: []string{"https://blog.boot.dev/link/one"},
		ImageURLs: []string{"https://blog.boot.dev/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}