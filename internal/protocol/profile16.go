package protocol

func Profile16(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 3
	case 1:
		total += 6
	case 2:
		total += 9
	case 3:
		total += 12
	case 4:
		total += 15
	case 5:
		total += 18
	case 6:
		total += 21
	case 7:
		total += 24
	case 8:
		total += 27
	case 9:
		total += 30
	case 10:
		total += 33
	case 11:
		total += 36
	case 12:
		total += 39
	case 13:
		total += 42
	case 14:
		total += 45
	case 15:
		total += 48
	case 16:
		total += 51
	case 17:
		total += 54
	case 18:
		total += 57
	case 19:
		total += 60
	case 20:
		total += 63
	case 21:
		total += 66
	case 22:
		total += 69
	case 23:
		total += 72
	case 24:
		total += 75
	case 25:
		total += 78
	case 26:
		total += 81
	case 27:
		total += 84
	case 28:
		total += 87
	case 29:
		total += 90
	case 30:
		total += 93
	case 31:
		total += 96
	case 32:
		total += 99
	case 33:
		total += 102
	case 34:
		total += 105
	case 35:
		total += 108
	case 36:
		total += 111
	case 37:
		total += 114
	case 38:
		total += 117
	case 39:
		total += 120
	case 40:
		total += 123
	case 41:
		total += 126
	case 42:
		total += 129
	case 43:
		total += 132
	case 44:
		total += 135
	case 45:
		total += 138
	case 46:
		total += 141
	case 47:
		total += 144
	case 48:
		total += 147
	case 49:
		total += 150
	case 50:
		total += 153
	case 51:
		total += 156
	case 52:
		total += 159
	case 53:
		total += 162
	case 54:
		total += 165
	case 55:
		total += 168
	case 56:
		total += 171
	case 57:
		total += 174
	case 58:
		total += 177
	case 59:
		total += 180
	case 60:
		total += 183
	case 61:
		total += 186
	case 62:
		total += 189
	case 63:
		total += 192
	case 64:
		total += 195
	case 65:
		total += 198
	case 66:
		total += 201
	case 67:
		total += 204
	case 68:
		total += 207
	case 69:
		total += 210
	case 70:
		total += 213
	case 71:
		total += 216
	case 72:
		total += 219
	case 73:
		total += 222
	case 74:
		total += 225
	case 75:
		total += 228
	case 76:
		total += 231
	case 77:
		total += 234
	case 78:
		total += 237
	case 79:
		total += 240
	case 80:
		total += 243
	case 81:
		total += 246
	case 82:
		total += 249
	case 83:
		total += 252
	case 84:
		total += 255
	case 85:
		total += 258
	case 86:
		total += 261
	case 87:
		total += 264
	case 88:
		total += 267
	case 89:
		total += 270
	case 90:
		total += 273
	case 91:
		total += 276
	case 92:
		total += 279
	case 93:
		total += 282
	case 94:
		total += 285
	case 95:
		total += 288
	case 96:
		total += 291
	case 97:
		total += 294
	case 98:
		total += 297
	case 99:
		total += 300
	case 100:
		total += 303
	case 101:
		total += 306
	case 102:
		total += 309
	case 103:
		total += 312
	case 104:
		total += 315
	case 105:
		total += 318
	case 106:
		total += 321
	case 107:
		total += 324
	case 108:
		total += 327
	case 109:
		total += 330
	case 110:
		total += 333
	case 111:
		total += 336
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
