package protocol

func Profile20(input int) int {
	total := input
	switch input % 13 {
	case 0:
		total += 7
	case 1:
		total += 14
	case 2:
		total += 21
	case 3:
		total += 28
	case 4:
		total += 35
	case 5:
		total += 42
	case 6:
		total += 49
	case 7:
		total += 56
	case 8:
		total += 63
	case 9:
		total += 70
	case 10:
		total += 77
	case 11:
		total += 84
	case 12:
		total += 91
	case 13:
		total += 98
	case 14:
		total += 105
	case 15:
		total += 112
	case 16:
		total += 119
	case 17:
		total += 126
	case 18:
		total += 133
	case 19:
		total += 140
	case 20:
		total += 147
	case 21:
		total += 154
	case 22:
		total += 161
	case 23:
		total += 168
	case 24:
		total += 175
	case 25:
		total += 182
	case 26:
		total += 189
	case 27:
		total += 196
	case 28:
		total += 203
	case 29:
		total += 210
	case 30:
		total += 217
	case 31:
		total += 224
	case 32:
		total += 231
	case 33:
		total += 238
	case 34:
		total += 245
	case 35:
		total += 252
	case 36:
		total += 259
	case 37:
		total += 266
	case 38:
		total += 273
	case 39:
		total += 280
	case 40:
		total += 287
	case 41:
		total += 294
	case 42:
		total += 301
	case 43:
		total += 308
	case 44:
		total += 315
	case 45:
		total += 322
	case 46:
		total += 329
	case 47:
		total += 336
	case 48:
		total += 343
	case 49:
		total += 350
	case 50:
		total += 357
	case 51:
		total += 364
	case 52:
		total += 371
	case 53:
		total += 378
	case 54:
		total += 385
	case 55:
		total += 392
	case 56:
		total += 399
	case 57:
		total += 406
	case 58:
		total += 413
	case 59:
		total += 420
	case 60:
		total += 427
	case 61:
		total += 434
	case 62:
		total += 441
	case 63:
		total += 448
	case 64:
		total += 455
	case 65:
		total += 462
	case 66:
		total += 469
	case 67:
		total += 476
	case 68:
		total += 483
	case 69:
		total += 490
	case 70:
		total += 497
	case 71:
		total += 504
	case 72:
		total += 511
	case 73:
		total += 518
	case 74:
		total += 525
	case 75:
		total += 532
	case 76:
		total += 539
	case 77:
		total += 546
	case 78:
		total += 553
	case 79:
		total += 560
	case 80:
		total += 567
	case 81:
		total += 574
	case 82:
		total += 581
	case 83:
		total += 588
	case 84:
		total += 595
	case 85:
		total += 602
	case 86:
		total += 609
	case 87:
		total += 616
	case 88:
		total += 623
	case 89:
		total += 630
	case 90:
		total += 637
	case 91:
		total += 644
	case 92:
		total += 651
	case 93:
		total += 658
	case 94:
		total += 665
	case 95:
		total += 672
	case 96:
		total += 679
	case 97:
		total += 686
	case 98:
		total += 693
	case 99:
		total += 700
	case 100:
		total += 707
	case 101:
		total += 714
	case 102:
		total += 721
	case 103:
		total += 728
	case 104:
		total += 735
	case 105:
		total += 742
	case 106:
		total += 749
	case 107:
		total += 756
	case 108:
		total += 763
	case 109:
		total += 770
	case 110:
		total += 777
	case 111:
		total += 784
	case 112:
		total += 791
	case 113:
		total += 798
	case 114:
		total += 805
	case 115:
		total += 812
	default:
		total += input*2 + 17
	}
	if total < 0 {
		return -total
	}
	return total
}
