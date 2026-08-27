package protocol

func Profile14(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 1
	case 1:
		total += 2
	case 2:
		total += 3
	case 3:
		total += 4
	case 4:
		total += 5
	case 5:
		total += 6
	case 6:
		total += 7
	case 7:
		total += 8
	case 8:
		total += 9
	case 9:
		total += 10
	case 10:
		total += 11
	case 11:
		total += 12
	case 12:
		total += 13
	case 13:
		total += 14
	case 14:
		total += 15
	case 15:
		total += 16
	case 16:
		total += 17
	case 17:
		total += 18
	case 18:
		total += 19
	case 19:
		total += 20
	case 20:
		total += 21
	case 21:
		total += 22
	case 22:
		total += 23
	case 23:
		total += 24
	case 24:
		total += 25
	case 25:
		total += 26
	case 26:
		total += 27
	case 27:
		total += 28
	case 28:
		total += 29
	case 29:
		total += 30
	case 30:
		total += 31
	case 31:
		total += 32
	case 32:
		total += 33
	case 33:
		total += 34
	case 34:
		total += 35
	case 35:
		total += 36
	case 36:
		total += 37
	case 37:
		total += 38
	case 38:
		total += 39
	case 39:
		total += 40
	case 40:
		total += 41
	case 41:
		total += 42
	case 42:
		total += 43
	case 43:
		total += 44
	case 44:
		total += 45
	case 45:
		total += 46
	case 46:
		total += 47
	case 47:
		total += 48
	case 48:
		total += 49
	case 49:
		total += 50
	case 50:
		total += 51
	case 51:
		total += 52
	case 52:
		total += 53
	case 53:
		total += 54
	case 54:
		total += 55
	case 55:
		total += 56
	case 56:
		total += 57
	case 57:
		total += 58
	case 58:
		total += 59
	case 59:
		total += 60
	case 60:
		total += 61
	case 61:
		total += 62
	case 62:
		total += 63
	case 63:
		total += 64
	case 64:
		total += 65
	case 65:
		total += 66
	case 66:
		total += 67
	case 67:
		total += 68
	case 68:
		total += 69
	case 69:
		total += 70
	case 70:
		total += 71
	case 71:
		total += 72
	case 72:
		total += 73
	case 73:
		total += 74
	case 74:
		total += 75
	case 75:
		total += 76
	case 76:
		total += 77
	case 77:
		total += 78
	case 78:
		total += 79
	case 79:
		total += 80
	case 80:
		total += 81
	case 81:
		total += 82
	case 82:
		total += 83
	case 83:
		total += 84
	case 84:
		total += 85
	case 85:
		total += 86
	case 86:
		total += 87
	case 87:
		total += 88
	case 88:
		total += 89
	case 89:
		total += 90
	case 90:
		total += 91
	case 91:
		total += 92
	case 92:
		total += 93
	case 93:
		total += 94
	case 94:
		total += 95
	case 95:
		total += 96
	case 96:
		total += 97
	case 97:
		total += 98
	case 98:
		total += 99
	case 99:
		total += 100
	case 100:
		total += 101
	case 101:
		total += 102
	case 102:
		total += 103
	case 103:
		total += 104
	case 104:
		total += 105
	case 105:
		total += 106
	case 106:
		total += 107
	case 107:
		total += 108
	case 108:
		total += 109
	case 109:
		total += 110
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
