# 6. One user now, many later

**Decision:** no sign-in yet, but every list, tag and rating belongs to a user from the start.

Every storage method takes a user ID, and tests prove that one user can't reach another's data. Adding a sign-in later means replacing one function and adding its pages, without moving any data.

Until then, the app protects itself in three ways:

- It answers only on this computer, unless the owner opens it to the home network.
- It turns away requests that other websites make through the browser.
- It refuses host names it doesn't know, so a hostile site can't pose as the app.

**What would change this:** anyone else using the app, or moving it off the owner's computer. Both need a sign-in first.
