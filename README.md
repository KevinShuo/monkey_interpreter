# MONKEY INTERPRETER （解释器）

### Lexer - 词法分析器

1. 建立token 对照列表

   

2. 逐步通过输入的文字获取到对应的**tokentype**


3. 识别词法时候需要处理
   - 数字 （10，20，30）
   - 单词 （Letter）
   - 跳过空格和换行符(当解释器对空格和换行符不敏感时候) `python就是对空格敏感的`
   - 关键词 （`IF`,`ELSE`,`RETURN`,`TRUE`,`FALSE`）
