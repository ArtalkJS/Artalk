# LaTeX

Academic websites often need LaTeX math rendering. To stay lightweight, Artalk does not bundle a LaTeX parser. You can add [KaTeX](https://katex.org/) and the Artalk KaTeX plugin to your page to enable LaTeX syntax in comments.

::: code-group

```html [Browser Inclusion]
<!-- 1. Include Katex -->
<link rel="stylesheet" href="https://unpkg.com/katex@0.16.7/dist/katex.min.css" />
<script src="https://unpkg.com/katex@0.16.7/dist/katex.min.js"></script>

<!-- 2. Include Artalk -->
<link href="/lib/artalk/Artalk.css" rel="stylesheet" />
<script src="/lib/artalk/Artalk.js"></script>

<!-- 3. Include Artalk Katex Plugin -->
<script src="https://unpkg.com/@artalk/plugin-katex/dist/artalk-plugin-katex.js"></script>
```

```ts [Node Inclusion]
// pnpm add katex @artalk/plugin-katex
import Artalk from 'artalk'
import { ArtalkKatexPlugin } from '@artalk/plugin-katex'
import 'katex/dist/katex.min.css'

Artalk.use(ArtalkKatexPlugin)
```

:::

Post a comment with a LaTeX formula:

```md
$$
P(A|B_1, B_2, \ldots, B_n) = \frac{P(B_1, B_2, \ldots, B_n|A) \cdot P(A)}{P(B_1, B_2, \ldots, B_n)}
$$
```

Rendered result:

![](/images/latex-support/1.png)
