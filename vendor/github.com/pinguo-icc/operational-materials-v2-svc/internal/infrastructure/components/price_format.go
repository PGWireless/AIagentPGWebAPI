package components

import (
	"fmt"
	"strings"
)

func FormatPrice(price float64, locale string, channel string, platform string) string {
	formattedPrice := ""
	if strings.ToLower(channel) == "googlemarket" {
		switch locale {
		case "th":
			formattedPrice = formatPriceForUSBToTHB(price)
		case "ja":
			formattedPrice = formatPriceUSBToJA(price, platform)
		default:
			formattedPrice = fmt.Sprintf("$%.2f", price)
		}
	} else {
		switch locale {
		case "zh-Hans", "zh-Hant":
			formattedPrice = formatPriceForCn(price)
		// PHP里这个注释了
		// case "th":
		// 	formattedPrice = formatPriceForUSBToTHB(price)
		case "ja":
			formattedPrice = formatPriceUSBToJA(price, platform)
		default:
			formattedPrice = fmt.Sprintf("$%.2f", price)
		}
	}

	return formattedPrice
}

func formatPriceUSBToJA(originPrice float64, platform string) string {
	price := fmt.Sprintf("%.2f", originPrice)
	// ios
	if platform == "ios" {
		switch price {
		case "0.99", "1.00":
			price = "120"
		case "1.99", "2.00":
			price = "240"
		case "2.99", "3.00":
			price = "360"
		case "3.99", "4.00":
			price = "480"
		default:
			break
		}
	} else if platform == "android" { // android
		switch price {
		case "1.00", "0.99":
			price = "99"
		case "1.99", "2.00":
			price = "199"
		case "2.99", "3.00":
			price = "350"
		case "3.99", "4.00":
			price = "420"
		}
	}

	return "¥" + price
}

func formatPriceForUSBToTHB(originPrice float64) string {
	price := fmt.Sprintf("%.2f", originPrice)
	switch price {
	case "0.99", "1.00":
		price = "฿30.00"
	case "1.99", "2.00":
		price = "฿60.00"
	case "3.00", "2.99":
		price = "฿90.00"
	case "5.00", "4.99":
		price = "฿150.00"
	default:
		price = "฿" + price
	}
	return price
}

func formatPriceForCn(originPrice float64) string {
	price := fmt.Sprintf("%.2f", originPrice)
	switch price {
	case "0.00":
		price = "¥" + price
	case "0.99", "1.00":
		price = "¥6.00"
	case "1.99", "2.00":
		price = "¥12.00"
	case "2.99", "3.00":
		price = "¥18.00"
	case "3.99", "4.00":
		price = "¥25"
	case "4.99", "5.00":
		price = "¥30"
	default:
		price = "$" + price
	}

	return price
}
