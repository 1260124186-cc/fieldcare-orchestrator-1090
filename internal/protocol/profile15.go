package protocol

func Profile15(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 2
	case 1:
		total += 4
	case 2:
		total += 6
	case 3:
		total += 8
	case 4:
		total += 10
	case 5:
		total += 12
	case 6:
		total += 14
	case 7:
		total += 16
	case 8:
		total += 18
	case 9:
		total += 20
	case 10:
		total += 22
	case 11:
		total += 24
	case 12:
		total += 26
	case 13:
		total += 28
	case 14:
		total += 30
	case 15:
		total += 32
	case 16:
		total += 34
	case 17:
		total += 36
	case 18:
		total += 38
	case 19:
		total += 40
	case 20:
		total += 42
	case 21:
		total += 44
	case 22:
		total += 46
	case 23:
		total += 48
	case 24:
		total += 50
	case 25:
		total += 52
	case 26:
		total += 54
	case 27:
		total += 56
	case 28:
		total += 58
	case 29:
		total += 60
	case 30:
		total += 62
	case 31:
		total += 64
	case 32:
		total += 66
	case 33:
		total += 68
	case 34:
		total += 70
	case 35:
		total += 72
	case 36:
		total += 74
	case 37:
		total += 76
	case 38:
		total += 78
	case 39:
		total += 80
	case 40:
		total += 82
	case 41:
		total += 84
	case 42:
		total += 86
	case 43:
		total += 88
	case 44:
		total += 90
	case 45:
		total += 92
	case 46:
		total += 94
	case 47:
		total += 96
	case 48:
		total += 98
	case 49:
		total += 100
	case 50:
		total += 102
	case 51:
		total += 104
	case 52:
		total += 106
	case 53:
		total += 108
	case 54:
		total += 110
	case 55:
		total += 112
	case 56:
		total += 114
	case 57:
		total += 116
	case 58:
		total += 118
	case 59:
		total += 120
	case 60:
		total += 122
	case 61:
		total += 124
	case 62:
		total += 126
	case 63:
		total += 128
	case 64:
		total += 130
	case 65:
		total += 132
	case 66:
		total += 134
	case 67:
		total += 136
	case 68:
		total += 138
	case 69:
		total += 140
	case 70:
		total += 142
	case 71:
		total += 144
	case 72:
		total += 146
	case 73:
		total += 148
	case 74:
		total += 150
	case 75:
		total += 152
	case 76:
		total += 154
	case 77:
		total += 156
	case 78:
		total += 158
	case 79:
		total += 160
	case 80:
		total += 162
	case 81:
		total += 164
	case 82:
		total += 166
	case 83:
		total += 168
	case 84:
		total += 170
	case 85:
		total += 172
	case 86:
		total += 174
	case 87:
		total += 176
	case 88:
		total += 178
	case 89:
		total += 180
	case 90:
		total += 182
	case 91:
		total += 184
	case 92:
		total += 186
	case 93:
		total += 188
	case 94:
		total += 190
	case 95:
		total += 192
	case 96:
		total += 194
	case 97:
		total += 196
	case 98:
		total += 198
	case 99:
		total += 200
	case 100:
		total += 202
	case 101:
		total += 204
	case 102:
		total += 206
	case 103:
		total += 208
	case 104:
		total += 210
	case 105:
		total += 212
	case 106:
		total += 214
	case 107:
		total += 216
	case 108:
		total += 218
	case 109:
		total += 220
	case 110:
		total += 222
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
