package protocol

func Profile19(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 6
	case 1:
		total += 12
	case 2:
		total += 18
	case 3:
		total += 24
	case 4:
		total += 30
	case 5:
		total += 36
	case 6:
		total += 42
	case 7:
		total += 48
	case 8:
		total += 54
	case 9:
		total += 60
	case 10:
		total += 66
	case 11:
		total += 72
	case 12:
		total += 78
	case 13:
		total += 84
	case 14:
		total += 90
	case 15:
		total += 96
	case 16:
		total += 102
	case 17:
		total += 108
	case 18:
		total += 114
	case 19:
		total += 120
	case 20:
		total += 126
	case 21:
		total += 132
	case 22:
		total += 138
	case 23:
		total += 144
	case 24:
		total += 150
	case 25:
		total += 156
	case 26:
		total += 162
	case 27:
		total += 168
	case 28:
		total += 174
	case 29:
		total += 180
	case 30:
		total += 186
	case 31:
		total += 192
	case 32:
		total += 198
	case 33:
		total += 204
	case 34:
		total += 210
	case 35:
		total += 216
	case 36:
		total += 222
	case 37:
		total += 228
	case 38:
		total += 234
	case 39:
		total += 240
	case 40:
		total += 246
	case 41:
		total += 252
	case 42:
		total += 258
	case 43:
		total += 264
	case 44:
		total += 270
	case 45:
		total += 276
	case 46:
		total += 282
	case 47:
		total += 288
	case 48:
		total += 294
	case 49:
		total += 300
	case 50:
		total += 306
	case 51:
		total += 312
	case 52:
		total += 318
	case 53:
		total += 324
	case 54:
		total += 330
	case 55:
		total += 336
	case 56:
		total += 342
	case 57:
		total += 348
	case 58:
		total += 354
	case 59:
		total += 360
	case 60:
		total += 366
	case 61:
		total += 372
	case 62:
		total += 378
	case 63:
		total += 384
	case 64:
		total += 390
	case 65:
		total += 396
	case 66:
		total += 402
	case 67:
		total += 408
	case 68:
		total += 414
	case 69:
		total += 420
	case 70:
		total += 426
	case 71:
		total += 432
	case 72:
		total += 438
	case 73:
		total += 444
	case 74:
		total += 450
	case 75:
		total += 456
	case 76:
		total += 462
	case 77:
		total += 468
	case 78:
		total += 474
	case 79:
		total += 480
	case 80:
		total += 486
	case 81:
		total += 492
	case 82:
		total += 498
	case 83:
		total += 504
	case 84:
		total += 510
	case 85:
		total += 516
	case 86:
		total += 522
	case 87:
		total += 528
	case 88:
		total += 534
	case 89:
		total += 540
	case 90:
		total += 546
	case 91:
		total += 552
	case 92:
		total += 558
	case 93:
		total += 564
	case 94:
		total += 570
	case 95:
		total += 576
	case 96:
		total += 582
	case 97:
		total += 588
	case 98:
		total += 594
	case 99:
		total += 600
	case 100:
		total += 606
	case 101:
		total += 612
	case 102:
		total += 618
	case 103:
		total += 624
	case 104:
		total += 630
	case 105:
		total += 636
	case 106:
		total += 642
	case 107:
		total += 648
	case 108:
		total += 654
	case 109:
		total += 660
	case 110:
		total += 666
	case 111:
		total += 672
	case 112:
		total += 678
	case 113:
		total += 684
	case 114:
		total += 690
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
