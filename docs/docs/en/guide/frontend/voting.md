# Voting

Artalk supports voting on comments and pages. Users can click the Up or Down button to vote. You can also sort the comment list by vote count so readers can find helpful comments faster.

## Comment Voting

Comment voting is enabled by default.

To enable or disable comment voting, open `Settings` in the Dashboard, go to `UI Settings`, and change `Vote Button`.

Environment variable for the vote button:

```
ATK_FRONTEND_VOTE=1
```

Configuration file for the vote button:

```yaml
frontend:
  vote: true
```

### Down Button

By default, Artalk hides the Down button. To show it, open `Settings` in the Dashboard, go to `UI Settings`, and enable `Vote Down Button`.

Environment variable for the Down button:

```
ATK_FRONTEND_VOTE_DOWN=1
```

Configuration file for the Down button:

```yaml
frontend:
  voteDown: true
```

## Page Voting

Artalk also supports voting on pages. Add these elements to your page, and Artalk initializes the voting buttons on load:

```html
<div>
  <span class="artalk-page-vote-up"></span>
  <span class="artalk-page-vote-down"></span>
</div>
```

### Voted Status Styling

When a user clicks a page voting button, Artalk adds the `active` class to the element:

```html
<span class="artalk-page-vote-up active"></span>
```

Style the voted state with CSS:

```css
.artalk-page-vote-up.active {
  color: #0083ff;
}
```

To change the default `active` class name, set `pageVote.activeClass` in the Artalk client configuration:

```js
Artalk.init({
  pageVote: {
    activeClass: 'active',
  },
})
```

### Custom Element Selectors

By default, Artalk looks for `.artalk-page-vote-up` and `.artalk-page-vote-down` as the voting buttons.

Set `pageVote.upBtnEl` and `pageVote.downBtnEl` in the Artalk client configuration to use custom selectors:

```js
Artalk.init({
  pageVote: {
    upBtnEl: '.artalk-page-vote-up',
    downBtnEl: '.artalk-page-vote-down',
  },
})
```

### Further Customizing Page Voting Buttons

If a voting button has no child elements, Artalk writes `Up (n)` into the element.

To render the vote count inside a separate element, add a child tag inside the button:

```html
<div class="artalk-page-vote">
  <span class="artalk-page-vote-up">
    👍 (<span class="artalk-page-vote-up-count"></span>)
  </span>
  <span class="artalk-page-vote-down">
    👎 (<span class="artalk-page-vote-down-count"></span>)
  </span>
</div>
```

You can also replace the text with icons or add custom styles.

The default vote count selectors are `.artalk-page-vote-up-count` and `.artalk-page-vote-down-count`.

Set `pageVote.upCountEl` and `pageVote.downCountEl` to customize those selectors:

```js
Artalk.init({
  pageVote: {
    upCountEl: '.artalk-page-vote-up-count',
    downCountEl: '.artalk-page-vote-down-count',
  },
})
```
