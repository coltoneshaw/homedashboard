package meals

import "testing"

func TestParseLine(t *testing.T) {
	t.Parallel()
	// want is "milli|unit|name|note"; "" means the line is left as written.
	for _, tc := range []struct{ in, want string }{
		// American
		{"2 cups flour, sifted", "2000|cup|flour|sifted"},
		{"1 cup sugar", "1000|cup|sugar|"},
		{"1/2 cup milk", "500|cup|milk|"},
		{"1 1/2 cups milk", "1500|cup|milk|"},
		{"1½ cups milk", "1500|cup|milk|"},
		{"½ cup butter, melted", "500|cup|butter|melted"},
		{"¾ tsp salt", "750|tsp|salt|"},
		{"1 ½ tsp vanilla", "1500|tsp|vanilla|"},
		{"1/3 cup honey", "333|cup|honey|"},
		{"2/3 cup oats", "667|cup|oats|"},
		{"1.5 lb chicken thighs", "1500|lb|chicken thighs|"},
		{"1 lb. ground beef", "1000|lb|ground beef|"},
		{"2 lbs potatoes, cubed", "2000|lb|potatoes|cubed"},
		{"3 tablespoons olive oil", "3000|tbsp|olive oil|"},
		{"1 Tbsp soy sauce", "1000|tbsp|soy sauce|"},
		{"2 tbsp. butter", "2000|tbsp|butter|"},
		{"1 teaspoon baking soda", "1000|tsp|baking soda|"},
		{"2 teaspoons cumin", "2000|tsp|cumin|"},
		{"8 oz cream cheese, softened", "8000|oz|cream cheese|softened"},
		{"12 ounces pasta", "12000|oz|pasta|"},
		{"1 pint cherry tomatoes", "1000|pint|cherry tomatoes|"},
		{"1 quart chicken broth", "1000|quart|chicken broth|"},
		{"1 gallon water", "1000|gallon|water|"},
		{"8 fl oz cream", "8000|fl oz|cream|"},
		{"3 cloves garlic, minced", "3000|clove|garlic|minced"},
		{"1 clove garlic", "1000|clove|garlic|"},
		{"2 cans black beans, drained", "2000|can|black beans|drained"},
		{"1 (14 oz) can tomatoes", "1000|can|tomatoes|14 oz"},
		{"1 (14.5 oz) can diced tomatoes, drained", "1000|can|diced tomatoes|14.5 oz, drained"},
		{"1 can (15 oz) chickpeas", "1000|can|chickpeas|15 oz"},
		{"1 cup (240 ml) milk", "1000|cup|milk|240 ml"},
		{"1 cup of sugar", "1000|cup|sugar|"},
		{"2 pinches salt", "2000|pinch|salt|"},
		{"1 pinch nutmeg", "1000|pinch|nutmeg|"},
		{"1 bunch cilantro", "1000|bunch|cilantro|"},
		{"2 sprigs thyme", "2000|sprig|thyme|"},
		{"4 slices bacon", "4000|slice|bacon|"},
		{"1 stick butter", "1000|stick|butter|"},
		{"1 head cauliflower", "1000|head|cauliflower|"},
		{"1 package tortillas", "1000|package|tortillas|"},
		// No unit
		{"3 eggs", "3000||eggs|"},
		{"3 large eggs, beaten", "3000||large eggs|beaten"},
		{"1 onion, diced", "1000||onion|diced"},
		{"2 medium carrots", "2000||medium carrots|"},
		{"1 lemon, juiced", "1000||lemon|juiced"},
		{"4 chicken breasts", "4000||chicken breasts|"},
		// Metric
		{"250 g flour", "250000|g|flour|"},
		{"250g flour", "250000|g|flour|"},
		{"500 grams beef mince", "500000|g|beef mince|"},
		{"1 kg potatoes", "1000|kg|potatoes|"},
		{"1.5 kg lamb shoulder", "1500|kg|lamb shoulder|"},
		{"200 ml cream", "200000|ml|cream|"},
		{"200ml cream", "200000|ml|cream|"},
		{"1 liter stock", "1000|l|stock|"},
		{"2 litres water", "2000|l|water|"},
		{"0.5 l milk", "500|l|milk|"},
		// Left as written
		{"2-3 cups flour", ""},
		{"2 - 3 tbsp oil", ""},
		{"2–3 cloves garlic", ""},
		{"1 to 2 tsp salt", ""},
		{"2 to 3 cups flour", ""},
		{"2 or 3 apples", ""},
		{"1/2-1 cup raisins", ""},
		{"2-3 carrots, chopped", ""},
		{"3 inch piece ginger", ""},
		{"3 inches ginger", ""},
		{"3 in. piece ginger", ""},
		{"2 cm piece ginger", ""},
		{"5 mm slices", ""},
		{"2 hours", ""},
		{"20 minutes", ""},
		{"10 min", ""},
		{"350 degrees F", ""},
		{"1 degree", ""},
		{"2 x tins", ""},
		{"2 by 4 pan", ""},
		{"2 c. flour", ""},
		{"2 T. flour", ""},
		{"7 up", ""},
		{"7 Up", ""},
		{"5 spice", ""},
		{"5 spice powder", ""},
		{"3 Musketeers bar", ""},
		{"100 grand bar", ""},
		{"57 sauce", ""},
		{"1000 island dressing", ""},
		{"2 tbsp. sugar", "2000|tbsp|sugar|"},
		{"2 eggs", "2000||eggs|"},
		{"1 cup flour ⅞", ""},
		{"1 cup ⅕ flour", ""},
		{"2 upgrades", "2000||upgrades|"},
		{"salt to taste", ""},
		{"Salt and pepper", ""},
		{"juice of 1 lemon", ""},
		{"a good handful of parsley", ""},
		{"whatever vegetables are left", ""},
		{"zest of 2 oranges", ""},
		{"cooking spray", ""},
		{"pinch of salt", ""},
		{"cup of sugar", ""},
		{"1 cup plus 2 tbsp flour", ""},
		{"1 cup + 2 tbsp flour", ""},
		{"1 tsp each of salt and pepper", ""},
		{"1/2-inch piece ginger", ""},
		{"3-inch cinnamon stick", ""},
		{"2 14 oz cans tomatoes", ""},
		{"2 cups 2% milk", ""},
		{"3-2 cups flour", ""},
		{"0 cups flour", ""},
		{"1/0 cup flour", ""},
		{"2lemons", ""},
		{"1 can", ""},
		{"2 cups", ""},
		{"2 cups, sifted", ""},
		{"1 (14 oz can tomatoes", ""},
		{"1 14 oz) can tomatoes", ""},
		{"2 T flour", ""},
		{"2 c flour", ""},
		{"1.2345 cups flour", ""},
		{"", ""},
		{"   ", ""},
	} {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			l, ok := parseLine(tc.in)
			got := ""
			if ok {
				got = itoa(l.Quantity.Reveal()) + "|" + l.Unit + "|" + l.Name + "|" + l.Note
			}
			if got != tc.want {
				t.Errorf("parseLine(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
