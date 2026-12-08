# Plano — CI seguido de deploy em Dev

- Manter o CI nos PRs e pushes existentes. Publicar a imagem validada pelo seu SHA nos pushes a `develop` e `main`.
- Chamar o workflow de deploy após o job de build, smoke test e publicação. Executar na VM de Dev apenas para pushes a `develop`.
- Instalar a imagem publicada pelo CI e esperar pelo health check. Validar o fluxo e o nome da imagem localmente. Recolher a evidência da VM quando o PR for integrado.

O âmbito é a ordem da pipeline e a verificação do serviço que já corre no Compose de Dev. O deploy de produção é tratado na [issue #36](https://github.com/metroisjustabus/ProjectMetroASD/issues/36).
