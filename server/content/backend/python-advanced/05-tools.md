---
title: 工程化：依赖、测试、日志与类型注解
summary: 掌握虚拟环境与依赖管理、pytest 单元测试、logging 日志配置以及类型注解与检查工具。
quiz:
  - question: "记录项目依赖版本以便他人复现环境的命令是？"
    options:
      - "pip freeze > requirements.txt"
      - "pip list --save"
      - "python save requirements"
    answer: 0
    explanation: "`pip freeze` 输出当前环境已安装包及版本，重定向到 requirements.txt 即可复现。"
  - question: "Python 中推荐用哪种方式输出日志？"
    options:
      - "logging 模块"
      - "print 到控制台"
      - "写入全局字符串"
    answer: 0
    explanation: "logging 支持级别、格式化、输出位置与上下文信息，比 print 更适合正式项目。"
---

## 虚拟环境与依赖

```bash
python -m venv .venv
source .venv/bin/activate        # Windows: .venv\Scripts\activate

pip install -r requirements.txt
pip freeze > requirements.txt
```

大型项目可以使用 `uv`、`poetry` 或 `pip-tools` 管理依赖锁定与分组。

## 单元测试 pytest

```python
# calc.py
def add(a: int, b: int) -> int:
    return a + b

def divide(a: float, b: float) -> float:
    if b == 0:
        raise ValueError("除数不能为 0")
    return a / b
```

```python
# test_calc.py
import pytest
from calc import add, divide

def test_add():
    assert add(1, 2) == 3

def test_divide_by_zero():
    with pytest.raises(ValueError):
        divide(1, 0)

@pytest.mark.parametrize("a,b,expected", [(2, 3, 6), (-1, 5, -5)])
def test_multiply(a, b, expected):
    assert a * b == expected
```

```bash
pip install pytest
pytest -q
```

## logging 日志

```python run
import logging

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s %(message)s",
)
logger = logging.getLogger("demo")

logger.debug("这条不会输出")
logger.info("服务启动完成")
logger.warning("磁盘空间不足 %d%%", 90)
```

## 类型注解与检查

```python run
from typing import Iterable

def average(numbers: Iterable[float]) -> float:
    values = list(numbers)
    if not values:
        raise ValueError("序列不能为空")
    return sum(values) / len(values)

print(average([80, 90, 100]))
```

运行静态检查工具可以发现潜在问题：

```bash
pip install mypy
mypy app.py
```

## 项目结构参考

```
myapp/
├─ app/
│  ├─ __init__.py
│  ├─ core/config.py
│  ├─ services/
│  └─ api/
├─ tests/
├─ requirements.txt
└─ pyproject.toml
```

> 恭喜你完成 Python 进阶课程！建议尝试用 FastAPI 或 Flask 写一个带测试与日志的小型服务。
