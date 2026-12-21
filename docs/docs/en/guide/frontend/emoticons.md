# Emoticons

You can change the emoticons configuration in the `Settings` page of the [Dashboard](./sidebar.md#settings), in the [configuration file](../backend/config.md#frontend-configuration-frontend), or through [environment variables](../env.md#client-configuration).

In the configuration file, set `frontend.emoticons` to the URL of an emoticons list:

```yaml
frontend:
  emoticons: https://raw.githubusercontent.com/ArtalkJS/Emoticons/master/grps/default.json
```

## Emoticon Presets

The Artalk community maintains a collection of emoticon presets. Visit [@ArtalkJS/Emoticons](https://github.com/ArtalkJS/Emoticons) to browse and add presets to your comment system.

## Supported Formats

### OwO Format

[OwO](https://github.com/DIYgod/OwO) is an open-source JavaScript plugin by [@DIYgod](https://github.com/DIYgod) that inserts emoticons into input boxes.

Artalk supports OwO format emoticon data files natively:

```yaml
frontend:
  emoticons: https://raw.githubusercontent.com/DIYgod/OwO/master/demo/OwO.json
  # Directly use OwO format emoticons ↑↑
```

You can also use community OwO emoticon repositories, for example [@2X-ercha/Twikoo-Magic](https://github.com/2X-ercha/Twikoo-Magic).

### Artalk Emoticon List File Standard Format

Artalk also supports its own standard format for emoticon list files:

```js
[
  {
    name: 'Emoji',
    type: 'emoticon', // Text type
    items: [
      { key: 'Hi', val: '|´・ω・)ノ' },
      { key: 'Happy', val: 'ヾ(≧∇≦*)ゝ' },
      //...
    ],
  },
  {
    name: 'Funny',
    type: 'image', // Image type
    items: [
      {
        key: 'Original Funny',
        val: '<Image URL>',
      },
      //...
    ],
  },
]
```

## Client Configuration

You can configure the emoticons list in the Artalk client:

```js
Artalk.init({
  // Default emoticon list, dynamically imported ↓↓
  emoticons:
    'https://raw.githubusercontent.com/ArtalkJS/Emoticons/master/grps/default.json',
})
```

::: tip

Emoticons configuration in the configuration file and the Dashboard overrides the client configuration.

:::

## Disabling Emoticons

Set `emoticons` to `false` to disable emoticons:

```js
Artalk.init({
  emoticons: false,
})
```

## Loading Methods

### Dynamic Loading

Set `emoticons` to the URL of an emoticon data file. Artalk loads the file when a user opens the emoticon picker.

```js
Artalk.init({
  emoticons: '<Emoticon Data File URL>',
})
```

Remote emoticon files support both Artalk and OwO formats. They also support nested and mixed loading.

### Static Loading

To avoid dynamic loading, define the emoticon list object directly in your page JavaScript:

```js
Artalk.init({
  emoticons: [
    {
      name: 'Emoji',
      type: 'emoticon', // Text type
      items: [
        { key: 'Hi', val: '|´・ω・)ノ' },
        { key: 'Happy', val: 'ヾ(≧∇≦*)ゝ' },
        //...
      ],
    },
    {
      name: 'Funny',
      type: 'image', // Image type
      items: [
        {
          key: 'Original Funny',
          val: '<Image URL>',
        },
        //...
      ],
    },
  ],
})
```

### Mixed Loading

Artalk supports mixing dynamic and static emoticon lists in one array:

```js
Artalk.init({
  emoticons: [
    // Dynamic loading
    'https://raw.githubusercontent.com/DIYgod/OwO/master/demo/OwO.json', // OwO format emoticons
    'https://raw.githubusercontent.com/qwqcode/huaji/master/huaji.json',
    // Static loading
    {
      name: 'Emoticon Name',
      type: 'emoticon', // Text type
      items: [
        { key: 'Go Master Ball', val: '(╯°A°)╯︵○○○' },
        //...
      ],
    },
  ],
})
```

### Nested Import

A remote emoticon file can reference other remote emoticon files:

```js
Artalk.init({
  emoticons: ['https://example.org/emoticons.json'],
})
```

Data in `emoticons.json`:

```json
[
  "https://example.org/other-emoticons.json",
  //...
  {
    // Artalk format, OwO format
    //...
  }
]
```
