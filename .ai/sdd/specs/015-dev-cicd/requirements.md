# Requisitos — CI seguido de deploy em Dev

| ID | Requisito | Origem |
|---|---|---|
| CD-01 | Um PR corre as validações do CI. A publicação e o deploy ficam reservados aos eventos previstos para cada branch. | NFR8 |
| CD-02 | O deploy de Dev instala a imagem que passou o smoke test, publicada com o SHA do push a `develop`. Uma falha no CI ou na publicação impede que o deploy arranque. | NFR5, NFR8 |
| CD-03 | O deploy espera até 60 segundos pelo health check do Core. A execução regista a imagem selecionada e falha se o serviço não ficar saudável. | NFR7, issue #12 |
