package inspect

// Префикс тела для magic-байтов в Lua (response_body_prefix).
const maxBodyPrefixBytes = 64

func bodyPrefix(body []byte) []byte {
	if len(body) == 0 {
		return nil
	}
	n := len(body)
	if n > maxBodyPrefixBytes {
		n = maxBodyPrefixBytes
	}
	out := make([]byte, n)
	copy(out, body)
	return out
}

// DetectBodyMagic — эвристика по первым байтам (не антивирус).
func DetectBodyMagic(body []byte) []string {
	if len(body) < 2 {
		return nil
	}
	var out []string
	add := func(label string) {
		for _, x := range out {
			if x == label {
				return
			}
		}
		out = append(out, label)
	}

	// PE / NE (DOS stub)
	if body[0] == 'M' && body[1] == 'Z' {
		add("pe")
	}
	// ELF
	if len(body) >= 4 && body[0] == 0x7f && body[1] == 'E' && body[2] == 'L' && body[3] == 'F' {
		add("elf")
	}
	// Mach-O
	if len(body) >= 4 {
		switch u32be(body[0:4]) {
		case 0xFEEDFACE, 0xFEEDFACF, 0xCEFAEDFE, 0xCFFAEDFE:
			add("macho")
		}
	}
	// PDF
	if len(body) >= 5 && string(body[:5]) == "%PDF-" {
		add("pdf")
	}
	// ZIP (jar, apk, docx, …)
	if len(body) >= 4 && body[0] == 'P' && body[1] == 'K' && (body[2] == 3 || body[2] == 5 || body[2] == 7) {
		add("zip")
	}
	// OLE / MSI / старый Office (доп. сигнал, не только установщик)
	if len(body) >= 8 &&
		body[0] == 0xD0 && body[1] == 0xCF && body[2] == 0x11 && body[3] == 0xE0 &&
		body[4] == 0xA1 && body[5] == 0xB1 && body[6] == 0x1A && body[7] == 0xE1 {
		add("ole_compound")
	}
	return out
}

func u32be(b []byte) uint32 {
	if len(b) < 4 {
		return 0
	}
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}