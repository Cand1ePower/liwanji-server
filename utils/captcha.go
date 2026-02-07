package utils

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"time"
)

// GenerateRandomCode 生成指定位数的随机数字验证码
func GenerateRandomCode(length int) string {
	rand.Seed(time.Now().UnixNano())
	code := ""
	for i := 0; i < length; i++ {
		code += fmt.Sprintf("%d", rand.Intn(10))
	}
	return code
}

// GenerateUUID 生成简单的UUID（用于captcha_id）
func GenerateUUID() string {
	return fmt.Sprintf("%d_%d", time.Now().UnixNano(), rand.Intn(100000))
}

// GenerateCaptcha 生成图片验证码
// 返回：验证码ID、base64编码的图片、答案
func GenerateCaptcha() (captchaID string, imageBase64 string, answer string, err error) {
	// 1. 生成4位数字验证码
	rand.Seed(time.Now().UnixNano())
	answer = fmt.Sprintf("%04d", rand.Intn(10000))

	// 2. 生成唯一ID
	captchaID = fmt.Sprintf("%d_%d", time.Now().UnixNano(), rand.Intn(10000))

	// 3. 创建图片（120x40像素）
	width, height := 120, 40
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// 4. 填充背景色（浅灰色）
	bgColor := color.RGBA{240, 240, 240, 255}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, bgColor)
		}
	}

	// 5. 添加噪点（随机点）
	noiseCount := 50
	for i := 0; i < noiseCount; i++ {
		x := rand.Intn(width)
		y := rand.Intn(height)
		noiseColor := color.RGBA{
			uint8(rand.Intn(200)),
			uint8(rand.Intn(200)),
			uint8(rand.Intn(200)),
			255,
		}
		img.Set(x, y, noiseColor)
	}

	// 6. 添加干扰线
	lineCount := 3
	for i := 0; i < lineCount; i++ {
		x1 := rand.Intn(width)
		y1 := rand.Intn(height)
		x2 := rand.Intn(width)
		y2 := rand.Intn(height)
		lineColor := color.RGBA{
			uint8(rand.Intn(150)),
			uint8(rand.Intn(150)),
			uint8(rand.Intn(150)),
			255,
		}
		drawLine(img, x1, y1, x2, y2, lineColor)
	}

	// 7. 绘制验证码文字（简化版：使用矩形代替，实际应该使用字体）
	// 这里使用简单的矩形块来模拟数字
	charWidth := 20
	charHeight := 30
	startX := 20
	startY := 5

	for i, char := range answer {
		// 为每个字符绘制一个带噪点的矩形块
		charX := startX + i*charWidth
		charY := startY

		// 字符颜色（深色）
		charColor := color.RGBA{
			uint8(rand.Intn(100)),
			uint8(rand.Intn(100)),
			uint8(rand.Intn(100)),
			255,
		}

		// 绘制字符区域（简化：使用矩形块）
		drawCharBlock(img, charX, charY, charWidth, charHeight, charColor, string(char))
	}

	// 8. 添加更多噪点
	for i := 0; i < 30; i++ {
		x := rand.Intn(width)
		y := rand.Intn(height)
		noiseColor := color.RGBA{
			uint8(rand.Intn(255)),
			uint8(rand.Intn(255)),
			uint8(rand.Intn(255)),
			255,
		}
		img.Set(x, y, noiseColor)
	}

	// 9. 将图片编码为PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", "", "", err
	}

	// 10. 转换为base64
	imageBase64 = base64.StdEncoding.EncodeToString(buf.Bytes())

	return captchaID, imageBase64, answer, nil
}

// drawLine 绘制直线（简化版Bresenham算法）
func drawLine(img *image.RGBA, x1, y1, x2, y2 int, c color.Color) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	if x1 > x2 {
		sx = -1
	}
	sy := 1
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy

	x, y := x1, y1
	for {
		img.Set(x, y, c)
		if x == x2 && y == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
	}
}

// drawCharBlock 绘制字符块（简化版，实际应该使用字体渲染）
func drawCharBlock(img *image.RGBA, x, y, width, height int, c color.Color, char string) {
	// 简化实现：绘制一个带字符标识的矩形块
	// 实际应该使用字体库（如 github.com/golang/freetype）来渲染文字

	// 绘制字符区域背景（稍微浅一点）
	bgColor := color.RGBA{255, 255, 255, 255}
	for py := y; py < y+height && py < img.Bounds().Dy(); py++ {
		for px := x; px < x+width && px < img.Bounds().Dx(); px++ {
			img.Set(px, py, bgColor)
		}
	}

	// 在中心位置绘制字符（使用简单的点阵）
	// 这里只是示例，实际应该使用字体渲染
	centerX := x + width/2
	centerY := y + height/2

	// 根据字符绘制简单的点阵（0-9）
	switch char {
	case "0":
		drawDigit0(img, centerX, centerY, c)
	case "1":
		drawDigit1(img, centerX, centerY, c)
	case "2":
		drawDigit2(img, centerX, centerY, c)
	case "3":
		drawDigit3(img, centerX, centerY, c)
	case "4":
		drawDigit4(img, centerX, centerY, c)
	case "5":
		drawDigit5(img, centerX, centerY, c)
	case "6":
		drawDigit6(img, centerX, centerY, c)
	case "7":
		drawDigit7(img, centerX, centerY, c)
	case "8":
		drawDigit8(img, centerX, centerY, c)
	case "9":
		drawDigit9(img, centerX, centerY, c)
	}
}

// 简单的数字点阵绘制函数（7段显示风格）
func drawDigit0(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx-5, cy-8, cx-5, cy, c)   // top-left
	drawSegment(img, cx+5, cy-8, cx+5, cy, c)   // top-right
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle (skip for 0)
	drawSegment(img, cx-5, cy, cx-5, cy+8, c)   // bottom-left
	drawSegment(img, cx+5, cy, cx+5, cy+8, c)   // bottom-right
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

func drawDigit1(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx+5, cy-8, cx+5, cy+8, c) // right
}

func drawDigit2(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx+5, cy-8, cx+5, cy, c)   // top-right
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
	drawSegment(img, cx-5, cy, cx-5, cy+8, c)   // bottom-left
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

func drawDigit3(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx+5, cy-8, cx+5, cy+8, c) // right
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

func drawDigit4(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx-5, cy, c)   // top-left
	drawSegment(img, cx+5, cy-8, cx+5, cy+8, c) // right
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
}

func drawDigit5(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx-5, cy-8, cx-5, cy, c)   // top-left
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
	drawSegment(img, cx+5, cy, cx+5, cy+8, c)   // bottom-right
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

func drawDigit6(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx-5, cy-8, cx-5, cy+8, c) // left
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
	drawSegment(img, cx+5, cy, cx+5, cy+8, c)   // bottom-right
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

func drawDigit7(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx+5, cy-8, cx+5, cy+8, c) // right
}

func drawDigit8(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx-5, cy-8, cx-5, cy+8, c) // left
	drawSegment(img, cx+5, cy-8, cx+5, cy+8, c) // right
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

func drawDigit9(img *image.RGBA, cx, cy int, c color.Color) {
	drawSegment(img, cx-5, cy-8, cx+5, cy-8, c) // top
	drawSegment(img, cx-5, cy-8, cx-5, cy, c)   // top-left
	drawSegment(img, cx+5, cy-8, cx+5, cy+8, c) // right
	drawSegment(img, cx-5, cy, cx+5, cy, c)     // middle
	drawSegment(img, cx-5, cy+8, cx+5, cy+8, c) // bottom
}

// drawSegment 绘制线段
func drawSegment(img *image.RGBA, x1, y1, x2, y2 int, c color.Color) {
	drawLine(img, x1, y1, x2, y2, c)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
