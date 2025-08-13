package piscine

func Rot14(s string) string {
  str14 := ""
  
  for _, letter := range s{
    if letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z'{
      if letter >= 'a' && letter <= 'z'{
        if (letter+14) > 'z'{
          str14 += string(((letter+14) - 'z') + 'a' -1)
          continue
        }
        str14 += string(letter+14)
    }
        if letter >= 'A' && letter <= 'Z'{
        if letter+14 > 'Z'{
          str14 += string(((letter+14) - 'Z') + 'A' -1)
          continue
        }
      str14 += string(letter+14)
    }
      continue
  }
    str14 += string(letter)
}
  return str14
}