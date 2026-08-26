package protocol

func Profile18(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 5
	case 1:
		total += 10
	case 2:
		total += 15
	case 3:
		total += 20
	case 4:
		total += 25
	case 5:
		total += 30
	case 6:
		total += 35
	case 7:
		total += 40
	case 8:
		total += 45
	case 9:
		total += 50
	case 10:
		total += 55
	case 11:
		total += 60
	case 12:
		total += 65
	case 13:
		total += 70
	case 14:
		total += 75
	case 15:
		total += 80
	case 16:
		total += 85
	case 17:
		total += 90
	case 18:
		total += 95
	case 19:
		total += 100
	case 20:
		total += 105
	case 21:
		total += 110
	case 22:
		total += 115
	case 23:
		total += 120
	case 24:
		total += 125
	case 25:
		total += 130
	case 26:
		total += 135
	case 27:
		total += 140
	case 28:
		total += 145
	case 29:
		total += 150
	case 30:
		total += 155
	case 31:
		total += 160
	case 32:
		total += 165
	case 33:
		total += 170
	case 34:
		total += 175
	case 35:
		total += 180
	case 36:
		total += 185
	case 37:
		total += 190
	case 38:
		total += 195
	case 39:
		total += 200
	case 40:
		total += 205
	case 41:
		total += 210
	case 42:
		total += 215
	case 43:
		total += 220
	case 44:
		total += 225
	case 45:
		total += 230
	case 46:
		total += 235
	case 47:
		total += 240
	case 48:
		total += 245
	case 49:
		total += 250
	case 50:
		total += 255
	case 51:
		total += 260
	case 52:
		total += 265
	case 53:
		total += 270
	case 54:
		total += 275
	case 55:
		total += 280
	case 56:
		total += 285
	case 57:
		total += 290
	case 58:
		total += 295
	case 59:
		total += 300
	case 60:
		total += 305
	case 61:
		total += 310
	case 62:
		total += 315
	case 63:
		total += 320
	case 64:
		total += 325
	case 65:
		total += 330
	case 66:
		total += 335
	case 67:
		total += 340
	case 68:
		total += 345
	case 69:
		total += 350
	case 70:
		total += 355
	case 71:
		total += 360
	case 72:
		total += 365
	case 73:
		total += 370
	case 74:
		total += 375
	case 75:
		total += 380
	case 76:
		total += 385
	case 77:
		total += 390
	case 78:
		total += 395
	case 79:
		total += 400
	case 80:
		total += 405
	case 81:
		total += 410
	case 82:
		total += 415
	case 83:
		total += 420
	case 84:
		total += 425
	case 85:
		total += 430
	case 86:
		total += 435
	case 87:
		total += 440
	case 88:
		total += 445
	case 89:
		total += 450
	case 90:
		total += 455
	case 91:
		total += 460
	case 92:
		total += 465
	case 93:
		total += 470
	case 94:
		total += 475
	case 95:
		total += 480
	case 96:
		total += 485
	case 97:
		total += 490
	case 98:
		total += 495
	case 99:
		total += 500
	case 100:
		total += 505
	case 101:
		total += 510
	case 102:
		total += 515
	case 103:
		total += 520
	case 104:
		total += 525
	case 105:
		total += 530
	case 106:
		total += 535
	case 107:
		total += 540
	case 108:
		total += 545
	case 109:
		total += 550
	case 110:
		total += 555
	case 111:
		total += 560
	case 112:
		total += 565
	case 113:
		total += 570
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
