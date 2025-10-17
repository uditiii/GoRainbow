func fire(i int) (int, int, int) {
	// Red to yellow to white
	if i%3 == 0 {
		return 255, 0, 0 // red
	} else if i%3 == 1 {
		return 255, 165, 0 // orange
	}
	return 255, 255, 0 // yellow
}

func ocean(i int) (int, int, int) {
	// Cyan to blue to purple
	if i%3 == 0 {
		return 0, 255, 255 // cyan
	} else if i%3 == 1 {
		return 0, 0, 255 // blue
	}
	return 75, 0, 130 // indigo
}

func forest(i int) (int, int, int) {
	// Green shades
	if i%3 == 0 {
		return 0, 255, 0 // lime
	} else if i%3 == 1 {
		return 34, 139, 34 // forest green
	}
	return 0, 100, 0 // dark green
}

func sunset(i int) (int, int, int) {
	// Orange to pink to purple
	if i%3 == 0 {
		return 255, 140, 0 // dark orange
	} else if i%3 == 1 {
		return 255, 105, 180 // hot pink
	}
	return 186, 85, 211 // medium orchid
}
