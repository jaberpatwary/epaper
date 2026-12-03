package domain

import (
	"regexp"
	"strings"
	"testing"
)

// What is no part of a story is taken out of its text: the site's code
// written out, the call to follow its opinion pages, another story's
// "Read more" card. The story's own words stay as they are.
func TestCleanDSBody(t *testing.T) {
	in := `<p>Women are more likely to give birth &lt;a href=&#34;https://pmc.ncbi.nlm.nih.gov/articles/PMC10230039/&#34;&gt;prematurely&lt;/a&gt;. Research shows it.</p>
<blockquote><p>The agencies involved: &amp;nbsp;Civil Aviation Authority, police and Ansar.</p></blockquote>
<figure><img src="https://www.thedailystar.net/sites/default/files/a.jpg" alt=""><figcaption>The court. Photo: Star</figcaption></figure>
<p>Rates fell below 5 &lt; 6 per cent, R&amp;D grew &amp; AT&amp;T said "yes".</p>
<figure><img src="https://www.thedailystar.net/sites/default/files/other.jpg" alt=""></figure>
<p>Read more</p>
<h3><a href="https://www.thedailystar.net/news/other-4333886" target="_blank" rel="noopener nofollow">Another story's headline</a></h3>
<p>The story goes on.</p>
<p><i>Views expressed in this article are the author&#39;s own.</i></p>
<p><i>Follow </i><a href="https://www.facebook.com/dsopinion"><i>The Daily Star Opinion on Facebook</i></a><i> for the latest opinions. To contribute your article or letter to The Daily Star Opinion, see our </i><a href="https://www.thedailystar.net/submission-guidelines"><i>guidelines for submission.</i></a></p>
`
	out, chars := CleanDSBody(in)
	for _, gone := range []string{"href=&#34;https://pmc", "&lt;a", "&lt;/a", "nbsp", "Read more", "Another story", "other.jpg", "Follow ", "guidelines"} {
		if strings.Contains(out, gone) {
			t.Errorf("still in the text: %q\n%s", gone, out)
		}
	}
	for _, stays := range []string{"give birth prematurely. Research shows it.", "involved:  Civil Aviation", "a.jpg", "<figcaption>The court. Photo: Star</figcaption>",
		"below 5 &lt; 6 per cent, R&amp;D grew &amp; AT&amp;T said &#34;yes&#34;.", "The story goes on.", "author&#39;s own."} {
		if !strings.Contains(out, stays) {
			t.Errorf("lost from the text: %q\n%s", stays, out)
		}
	}
	// (Its length is its text's, the photos' captions left out, as the
	// reading counts it.)
	figures := regexp.MustCompile(`(?s)<figure>.*?</figure>`)
	if want := len(PlainText(figures.ReplaceAllString(out, ""))); chars < want-10 || chars > want+10 {
		t.Errorf("text length %d, its text reads %d", chars, want)
	}
	// A story with none of it keeps its text as it is.
	plain := "<p>One.<br>Two lines.</p>\n<h3>Two</h3>\n<ul><li>a</li><li>b</li></ul>\n"
	if out, _ := CleanDSBody(plain); out != plain {
		t.Errorf("a clean text changed:\n%q\n%q", plain, out)
	}
}
