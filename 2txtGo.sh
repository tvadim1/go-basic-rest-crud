#!/bin/bash
OUTPUT="all-src.txt"

# если скрипт не запускается из-за символов Windows, можно удалить их командой:
# sed -i 's/\r//' 2txtGo.sh

# Очищаем файл
> "$OUTPUT"

# Ищем файлы в текущем каталоге
find ./ -type f \
    -not -path "./.git/*" \
    -not -path "./vendor/*" \
    -not -path "./.vscode/*" \
    -not -name "all-src.txt" \
| while read -r file; do
# Пропускаем очевидно бинарные файлы
    if file -b "$file" | grep -q -v "\(binary\|executable\|image\|compressed\)"; then
        echo "=== $file ===" >> "$OUTPUT"
	# Пытаемся прочитать файл
        cat "$file" 2>/dev/null >> "$OUTPUT" || echo "[ошибка чтения]" >> "$OUTPUT"
        echo "" >> "$OUTPUT"
        echo "" >> "$OUTPUT"
    fi
done

echo "Done: $OUTPUT"