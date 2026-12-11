# CI/CD de desenvolvimento

A [issue #12](https://github.com/metroisjustabus/ProjectMetroASD/issues/12) pede um deploy de desenvolvimento verificável. Um push à `develop` inicia dois workflows independentes. O CD atual pode instalar uma imagem construída à parte enquanto o CI valida o commit.

A VM de Dev deve receber a imagem que o CI testou e publicou. O job de deploy deve verificar a saúde da aplicação instalada.
