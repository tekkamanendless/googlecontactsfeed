package googlecontactsfeed

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGoogleContact(t *testing.T) {
	t.Run("Standard", func(t *testing.T) {
		contents := strings.TrimSpace(`
<?xml version='1.0' encoding='UTF-8'?>
<feed xmlns='http://www.w3.org/2005/Atom' xmlns:gd='http://schemas.google.com/g/2005' xmlns:batch='http://schemas.google.com/gdata/batch' xmlns:gContact='http://schemas.google.com/contact/2008' xmlns:openSearch='http://a9.com/-/spec/opensearch/1.1/' gd:etag='&quot;FVoRRAhEASliK3k4UQ..&quot;'>
  <entry gd:etag="&quot;SHgzfzxVKyt7I2A9Xh9VFEkNQwU.&quot;">
    <id>http://www.google.com/m8/feeds/contacts/example.com/base/700186ea8a132f05</id>
    <updated>2026-12-05T05:10:19.687Z</updated>
    <app:edited xmlns:app="http://www.w3.org/2007/app">2026-12-05T05:10:19.687Z</app:edited>
    <category scheme="http://schemas.google.com/g/2005#kind" term="http://schemas.google.com/contact/2008#contact"/>
    <title>John Doe</title>
    <gd:name>
      <gd:givenName>John</gd:givenName>
      <gd:familyName>Doe</gd:familyName>
      <gd:fullName>John Doe</gd:fullName>
    </gd:name>
    <link rel="http://schemas.google.com/contacts/2008/rel#photo" type="image/*" href="https://www.google.com/m8/feeds/photos/media/example.com/700186ea8a132f05"/>
    <link rel="self" type="application/atom+xml" href="https://www.google.com/m8/feeds/contacts/example.com/full/700186ea8a132f05"/>
    <link rel="edit" type="application/atom+xml" href="https://www.google.com/m8/feeds/contacts/example.com/full/700186ea8a132f05/1796447419687974"/>
  </entry>
</feed>
`)
		var feed ContactFeed
		err := xml.Unmarshal([]byte(contents), &feed)
		require.NoError(t, err)
		assert.Equal(t, "", feed.NextPageURL())

		require.Len(t, feed.Entries, 1)
		contact := feed.Entries[0]
		require.False(t, bool(contact.Deleted))
		require.Equal(t, "John Doe", contact.Title)
		require.Equal(t, "John", contact.Name.GivenName)
		require.Equal(t, "Doe", contact.Name.FamilyName)
		require.Equal(t, "John Doe", contact.Name.FullName)
		assert.Equal(t, "https://www.google.com/m8/feeds/contacts/example.com/full/700186ea8a132f05/1796447419687974", contact.EditURL())

		t.Run("Reencode", func(t *testing.T) {
			reencoded, err := xml.Marshal(feed)
			require.NoError(t, err)

			var vreencodedFeed ContactFeed
			err = xml.Unmarshal(reencoded, &vreencodedFeed)
			require.NoError(t, err)
			assert.Equal(t, feed, vreencodedFeed)
		})
	})
	t.Run("Deleted", func(t *testing.T) {
		contents := strings.TrimSpace(`
<?xml version='1.0' encoding='UTF-8'?>
<feed xmlns='http://www.w3.org/2005/Atom' xmlns:gd='http://schemas.google.com/g/2005' xmlns:batch='http://schemas.google.com/gdata/batch' xmlns:gContact='http://schemas.google.com/contact/2008' xmlns:openSearch='http://a9.com/-/spec/opensearch/1.1/' gd:etag='&quot;FVoRRAhEASliK3k4UQ..&quot;'>
  <entry gd:etag="&quot;SHgzfzxVKyt7I2A9Xh9VFEkNQwU.&quot;">
    <id>http://www.google.com/m8/feeds/contacts/example.com/base/700186ea8a132f05</id>
    <updated>2026-12-05T05:10:19.687Z</updated>
    <app:edited xmlns:app="http://www.w3.org/2007/app">2026-12-05T05:10:19.687Z</app:edited>
    <category scheme="http://schemas.google.com/g/2005#kind" term="http://schemas.google.com/contact/2008#contact"/>
    <title/>
    <link rel="http://schemas.google.com/contacts/2008/rel#photo" type="image/*" href="https://www.google.com/m8/feeds/photos/media/example.com/700186ea8a132f05"/>
    <link rel="self" type="application/atom+xml" href="https://www.google.com/m8/feeds/contacts/example.com/full/700186ea8a132f05"/>
    <link rel="edit" type="application/atom+xml" href="https://www.google.com/m8/feeds/contacts/example.com/full/700186ea8a132f05/1796447419687974"/>
    <gd:deleted/>
  </entry>
</feed>
`)
		var feed ContactFeed
		err := xml.Unmarshal([]byte(contents), &feed)
		require.NoError(t, err)
		assert.Equal(t, "", feed.NextPageURL())

		require.Len(t, feed.Entries, 1)
		contact := feed.Entries[0]
		require.NoError(t, err)
		require.True(t, bool(contact.Deleted))
		assert.Equal(t, "https://www.google.com/m8/feeds/contacts/example.com/full/700186ea8a132f05/1796447419687974", contact.EditURL())

		t.Run("Reencode", func(t *testing.T) {
			reencoded, err := xml.Marshal(feed)
			require.NoError(t, err)

			var vreencodedFeed ContactFeed
			err = xml.Unmarshal(reencoded, &vreencodedFeed)
			require.NoError(t, err)
			assert.Equal(t, feed, vreencodedFeed)
		})
	})
}
