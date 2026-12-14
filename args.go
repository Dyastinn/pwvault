package main

import "flag"

// parseInterspersed parses args with fs and returns the words that are not
// flags, so flags can come before or after them: `edit gmail1 -p` and
// `edit -p gmail1` both work.
//
// fs.Parse stops at the first word that is not a flag. So each time it stops,
// that word is kept and parsing goes on from the word after it.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return words, nil
		}
		words = append(words, fs.Arg(0))
		args = fs.Args()[1:]
	}
}
