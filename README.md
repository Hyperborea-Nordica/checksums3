# Checksum Utilities

Консольные утилиты для вычисления контрольных сумм файлов на языках Go и Rust.

## Утилиты

### Основные хэш-функции
- `crc32sum` - вычисление CRC32 суммы
- `md5sum` - вычисление MD5 хэша
- `sha1sum` - вычисление SHA1 хэша
- `sha256sum` - вычисление SHA-256 хэша

### Дополнительные хэш-функции (в подпапке cli/)

#### MurmurHash семейство
- `murmur1` - вычисление оригинального MurmurHash1
- `murmur2` - вычисление оригинального MurmurHash2
- `murmur3` - вычисление MurmurHash3

#### Быстрые не-криптографические хэши
- `xxhash` - сверхбыстрый xxHash64 (идеален для больших файлов, используется в базах данных)

#### Современные криптографические хэши
- `blake2` - BLAKE2b-256 (быстрее SHA-256, такой же безопасный, финалист SHA-3)

#### Защищенные хэши
- `siphash` - SipHash (защищен от DoS-атак, используется в Rust HashMap и Python dict)

**Примечание:** Теперь используются правильные реализации оригинальных алгоритмов MurmurHash1 и MurmurHash2 с использованием специализированных библиотек (github.com/zeebo/murmur для Go и murmurhash32 для Rust).

## Сборка

### Go версии

```bash
# Основные утилиты
cd go
go build crc32sum.go
go build md5sum.go
go build sha1sum.go
go build sha256sum.go

# Дополнительные утилиты
cd ../cli/go
go mod tidy
go build murmur1.go murmur2.go murmur3.go xxhash.go blake2.go siphash.go
```

### Rust версии

```bash
# Основные утилиты
cd rust
cargo build --release

# Дополнительные утилиты
cd ../cli/rust
cargo build --release
```

Это создаст бинарные файлы в соответствующих `target/release/` директориях:
- Основные: `crc32sum.exe`, `md5sum.exe`, `sha1sum.exe`, `sha256sum.exe`
- Дополнительные: `murmur1.exe`, `murmur2.exe`, `murmur3.exe`, `xxhash.exe`, `blake2.exe`, `siphash.exe`

## Использование

Все утилиты принимают один или несколько файлов как аргументы и выводят результат в формате:

```
хэш  имя_файла
```

### Примеры

```bash
# Основные утилиты - Go версии
./go/crc32sum.exe file.txt
./go/md5sum.exe file.txt
./go/sha1sum.exe file.txt
./go/sha256sum.exe file.txt

# Основные утилиты - Rust версии
./rust/target/release/crc32sum.exe file.txt
./rust/target/release/md5sum.exe file.txt
./rust/target/release/sha1sum.exe file.txt
./rust/target/release/sha256sum.exe file.txt

# Дополнительные утилиты - Go версии
./cli/go/murmur1.exe file.txt
./cli/go/murmur2.exe file.txt
./cli/go/murmur3.exe file.txt
./cli/go/xxhash.exe file.txt
./cli/go/blake2.exe file.txt
./cli/go/siphash.exe file.txt

# Дополнительные утилиты - Rust версии
./cli/rust/target/release/murmur1.exe file.txt
./cli/rust/target/release/murmur2.exe file.txt
./cli/rust/target/release/murmur3.exe file.txt
./cli/rust/target/release/xxhash.exe file.txt
./cli/rust/target/release/blake2.exe file.txt
./cli/rust/target/release/siphash.exe file.txt

# Несколько файлов
crc32sum.exe file1.txt file2.txt file3.txt
murmur3.exe file1.txt file2.txt file3.txt
xxhash.exe file1.txt file2.txt file3.txt
```

### Вывод ошибок

Если файл не найден или не может быть прочитан, утилита выведет сообщение об ошибке в stderr и продолжит обработку следующих файлов.

## Тестирование

Для тестирования можно создать тестовый файл и сравнить результаты с системными утилитами:

```bash
echo "test content" > test.txt

# Сравнение с системными утилитами (если установлены)
crc32sum.exe test.txt
md5sum.exe test.txt
sha1sum.exe test.txt
```
