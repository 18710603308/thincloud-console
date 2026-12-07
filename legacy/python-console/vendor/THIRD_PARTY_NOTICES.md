# Third-Party Notices

## PyMySQL 2.2.8

- **License**: MIT License
- **Copyright**: Copyright (c) 2010–2024 PyMySQL contributors
- **Source**: https://github.com/PyMySQL/PyMySQL
- **Vendored location**: `console/vendor/pymysql/`
- **Reason**: pure-Python MySQL driver, no C extension; bundled so the console
  runs offline without `pip install`.

### MIT License Text

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## CPython 3.12.16 (bundled only in offline archives)

- **Source**: [python-build-standalone](https://github.com/astral-sh/python-build-standalone)
  release `20261201`, `install_only` relocatable tarballs.
- **License**: PSF-2.0 / Apache-2.0; the bundled `runtime/` directory carries
  its own license text.
- **Why bundled**: the offline archive runs on machines without a Python
  installation. The interpreter and standard library are unchanged upstream
  builds; no third-party Python packages are added to `site-packages`.
