package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"carbonizer/internal/highlighter"
	"carbonizer/internal/renderer"
)

var (
	outputPath string
	theme      string
	fontSize   int
	bgColor    string
	padding    int
	imageWidth int
	lineHeight float64
)

var rootCmd = &cobra.Command{
	Use:   "carbonizer <file>",
	Short: "Generate beautiful code screenshots",
	Long:  "Carbonizer creates beautiful images from source code files with syntax highlighting.",
	Args:  cobra.ExactArgs(1),
	RunE:  run,
}

func init() {
	rootCmd.Flags().StringVarP(&outputPath, "output", "o", "code.png", "Output file path")
	rootCmd.Flags().StringVarP(&theme, "theme", "t", "dracula", "Chroma theme (dracula, monokai, github, etc.)")
	rootCmd.Flags().IntVarP(&fontSize, "font-size", "s", 18, "Font size in points")
	rootCmd.Flags().StringVarP(&bgColor, "bg", "b", "#000000", "Background color (hex)")
	rootCmd.Flags().IntVarP(&padding, "padding", "p", 40, "Padding in pixels")
	rootCmd.Flags().IntVarP(&imageWidth, "width", "w", 800, "Image width in pixels")
	rootCmd.Flags().Float64Var(&lineHeight, "line-height", 24, "Line height in pixels")
}

func run(cmd *cobra.Command, args []string) error {
	inputPath := args[0]

	code, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	highlight, err := highlighter.New(inputPath, theme)
	if err != nil {
		return fmt.Errorf("failed to create highlighter: %w", err)
	}

	config := renderer.Config{
		FontSize:   float64(fontSize),
		Padding:    float64(padding),
		BgColor:    bgColor,
		Width:      float64(imageWidth),
		LineHeight: lineHeight,
		FileName:   filepath.Base(inputPath),
	}

	r, err := renderer.New(string(code), highlight, config)
	if err != nil {
		return fmt.Errorf("failed to create renderer: %w", err)
	}

	fontBytes, err := getFont()
	if err != nil {
		return fmt.Errorf("failed to load font: %w", err)
	}

	if err := r.SetFont(fontBytes); err != nil {
		return fmt.Errorf("failed to set font: %w", err)
	}

	if err := r.Render(string(code)); err != nil {
		return fmt.Errorf("failed to render: %w", err)
	}

	outputDir := filepath.Dir(outputPath)
	if outputDir != "" && outputDir != "." {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return fmt.Errorf("failed to create output directory: %w", err)
		}
	}

	if err := r.SavePNG(outputPath); err != nil {
		return fmt.Errorf("failed to save image: %w", err)
	}

	fmt.Printf("Image saved to %s\n", outputPath)
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func getFont() ([]byte, error) {
	fontData, err := fontsFS.ReadFile("assets/fonts/JetBrainsMono-Regular.ttf")
	if err != nil {
		return nil, fmt.Errorf("embedded font not found: %w", err)
	}
	return fontData, nil
}
