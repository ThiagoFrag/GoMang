# MangaScraper

API de manga scraping portátil. Use como biblioteca Go ou como servidor HTTP para qualquer linguagem.

## Instalação

```bash
go get github.com/ThiagoFrag/mangascraper
```

## Uso como Servidor HTTP (Recomendado para Flutter/Mobile)

### Rodar o servidor

```bash
# Clonar
git clone https://github.com/ThiagoFrag/mangascraper
cd mangascraper

# Rodar
go run cmd/server/main.go -port 8080

# Ou compilar
go build -o mangascraper-server cmd/server/main.go
./mangascraper-server -port 8080
```

### Endpoints da API

| Endpoint | Descrição |
|----------|-----------|
| `GET /api/sources` | Lista fontes disponíveis |
| `GET /api/mangas?source=X&page=1` | Lista mangás paginado |
| `GET /api/search?q=query` | Busca em todas as fontes |
| `GET /api/search?source=X&q=query` | Busca em fonte específica |
| `GET /api/manga/details?url=X` | Detalhes do mangá |
| `GET /api/manga/chapters?url=X` | Capítulos do mangá |
| `GET /api/chapter/pages?url=X` | Páginas do capítulo |
| `GET /api/genres` | Gêneros de todas as fontes |
| `GET /api/popular?source=X` | Mangás populares |
| `GET /api/latest?source=X` | Atualizações recentes |

### Exemplos de Resposta

**GET /api/sources**
```json
[
  {"name": "mangalivre.to", "displayName": "MangaLivre.to", "baseUrl": "https://mangalivre.to"},
  {"name": "mangalivre.blog", "displayName": "MangaLivre.blog", "baseUrl": "https://mangalivre.blog"}
]
```

**GET /api/mangas?source=mangalivre.blog&page=1**
```json
{
  "mangas": [
    {"id": "one-piece", "title": "One Piece", "image": "...", "url": "..."}
  ],
  "page": 1,
  "totalPages": 41,
  "source": "mangalivre.blog"
}
```

## Uso no Flutter

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

class MangaScraperClient {
  final String baseUrl;
  
  MangaScraperClient({this.baseUrl = 'http://localhost:8080'});
  
  Future<List<dynamic>> getSources() async {
    final response = await http.get(Uri.parse('\/api/sources'));
    return jsonDecode(response.body);
  }
  
  Future<Map<String, dynamic>> getMangas(String source, int page) async {
    final response = await http.get(
      Uri.parse('\/api/mangas?source=\&page=\')
    );
    return jsonDecode(response.body);
  }
  
  Future<List<dynamic>> search(String query) async {
    final response = await http.get(
      Uri.parse('\/api/search?q=\')
    );
    return jsonDecode(response.body);
  }
  
  Future<Map<String, dynamic>> getChapters(String mangaUrl) async {
    final response = await http.get(
      Uri.parse('\/api/manga/chapters?url=\')
    );
    return jsonDecode(response.body);
  }
  
  Future<Map<String, dynamic>> getPages(String chapterUrl) async {
    final response = await http.get(
      Uri.parse('\/api/chapter/pages?url=\')
    );
    return jsonDecode(response.body);
  }
}
```

## Uso como Biblioteca Go

```go
package main

import (
    "fmt"
    "github.com/ThiagoFrag/mangascraper"
)

func main() {
    scraper := mangascraper.New()
    
    // Listar fontes
    sources := scraper.GetSources()
    
    // Buscar mangás
    mangas, totalPages, _ := scraper.GetAllMangas("mangalivre.blog", 1)
    
    // Capítulos
    chapters, _ := scraper.GetChapters(mangas[0].URL)
    
    // Páginas
    pages, _ := scraper.GetChapterPages(chapters[0].URL)
    
    fmt.Printf("Found %d pages\n", len(pages))
}
```

## Deploy

### Docker

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o mangascraper-server cmd/server/main.go

FROM alpine:latest
COPY --from=builder /app/mangascraper-server /usr/local/bin/
EXPOSE 8080
CMD ["mangascraper-server", "-port", "8080"]
```

### Compilar para múltiplas plataformas

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o mangascraper-server.exe cmd/server/main.go

# Linux
GOOS=linux GOARCH=amd64 go build -o mangascraper-server cmd/server/main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -o mangascraper-server-mac cmd/server/main.go

# Android (ARM64)
GOOS=linux GOARCH=arm64 go build -o mangascraper-server-arm64 cmd/server/main.go
```

## Fontes Suportadas

- **mangalivre.to** - MangaLivre.to (Madara theme)
- **mangalivre.blog** - MangaLivre.blog (SlimeRead theme, 400+ mangás)

## Licença

MIT
