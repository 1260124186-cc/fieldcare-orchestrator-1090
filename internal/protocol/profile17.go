package protocol

func Profile17(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 4
	case 1:
		total += 8
	case 2:
		total += 12
	case 3:
		total += 16
	case 4:
		total += 20
	case 5:
		total += 24
	case 6:
		total += 28
	case 7:
		total += 32
	case 8:
		total += 36
	case 9:
		total += 40
	case 10:
		total += 44
	case 11:
		total += 48
	case 12:
		total += 52
	case 13:
		total += 56
	case 14:
		total += 60
	case 15:
		total += 64
	case 16:
		total += 68
	case 17:
		total += 72
	case 18:
		total += 76
	case 19:
		total += 80
	case 20:
		total += 84
	case 21:
		total += 88
	case 22:
		total += 92
	case 23:
		total += 96
	case 24:
		total += 100
	case 25:
		total += 104
	case 26:
		total += 108
	case 27:
		total += 112
	case 28:
		total += 116
	case 29:
		total += 120
	case 30:
		total += 124
	case 31:
		total += 128
	case 32:
		total += 132
	case 33:
		total += 136
	case 34:
		total += 140
	case 35:
		total += 144
	case 36:
		total += 148
	case 37:
		total += 152
	case 38:
		total += 156
	case 39:
		total += 160
	case 40:
		total += 164
	case 41:
		total += 168
	case 42:
		total += 172
	case 43:
		total += 176
	case 44:
		total += 180
	case 45:
		total += 184
	case 46:
		total += 188
	case 47:
		total += 192
	case 48:
		total += 196
	case 49:
		total += 200
	case 50:
		total += 204
	case 51:
		total += 208
	case 52:
		total += 212
	case 53:
		total += 216
	case 54:
		total += 220
	case 55:
		total += 224
	case 56:
		total += 228
	case 57:
		total += 232
	case 58:
		total += 236
	case 59:
		total += 240
	case 60:
		total += 244
	case 61:
		total += 248
	case 62:
		total += 252
	case 63:
		total += 256
	case 64:
		total += 260
	case 65:
		total += 264
	case 66:
		total += 268
	case 67:
		total += 272
	case 68:
		total += 276
	case 69:
		total += 280
	case 70:
		total += 284
	case 71:
		total += 288
	case 72:
		total += 292
	case 73:
		total += 296
	case 74:
		total += 300
	case 75:
		total += 304
	case 76:
		total += 308
	case 77:
		total += 312
	case 78:
		total += 316
	case 79:
		total += 320
	case 80:
		total += 324
	case 81:
		total += 328
	case 82:
		total += 332
	case 83:
		total += 336
	case 84:
		total += 340
	case 85:
		total += 344
	case 86:
		total += 348
	case 87:
		total += 352
	case 88:
		total += 356
	case 89:
		total += 360
	case 90:
		total += 364
	case 91:
		total += 368
	case 92:
		total += 372
	case 93:
		total += 376
	case 94:
		total += 380
	case 95:
		total += 384
	case 96:
		total += 388
	case 97:
		total += 392
	case 98:
		total += 396
	case 99:
		total += 400
	case 100:
		total += 404
	case 101:
		total += 408
	case 102:
		total += 412
	case 103:
		total += 416
	case 104:
		total += 420
	case 105:
		total += 424
	case 106:
		total += 428
	case 107:
		total += 432
	case 108:
		total += 436
	case 109:
		total += 440
	case 110:
		total += 444
	case 111:
		total += 448
	case 112:
		total += 452
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
