# Plano — Gestão da rede e horários por Staff

## Objetivo

Resolver a #86 em `feature/M3-staff-network-management` a partir de `develop` (incluindo #79). Implementar API Staff no Core e interface de gestão, respeitando P7, AM-01, AM-02 e MI-07.

## Decisões propostas para aprovação

1. **Catálogo:** criar e editar linhas (código único e estável, nome, cor e estado ativo) e paragens (código, nome, zona, coordenadas opcionais e estado). Permitir gerir a sequência ordenada de paragens de uma linha. Uma linha inativa ou paragem retirada não é eliminada; validar referências e impedir gerar percursos inválidos.
2. **Horários recorrentes:** Staff cria, edita e desativa partidas por linha, tipo de dia, sentido, hora de Lisboa e lotação. A gestão mantém o modelo trip_template/trip_instance aprovado; mudanças de horário geram versões, sem modificar dados das instâncias publicadas.
3. **Calendário:** gerir novas exceções por data, com motivo e tipo de dia. Alterações a calendários e horários existentes aplicam-se às datas ainda não materializadas para o conjunto afetado. As instâncias de viagem e ocorrências de paragem já publicadas conservam IDs, horas, histórico e estado; alterações operacionais sobre essas viagens usam o fluxo de perturbações (#22/#82). A UI informa a primeira data aplicável.
4. **Modelo:** propor migração aditiva/por versionamento para conservação de linhas/paragens, associações de percurso e templates (por exemplo, indicador de atividade e início de vigência para versões). Os detalhes, nomes e índices são apresentados no desenho para aprovação, e o modelo em Dados_Seed é atualizado só após aprovação. Nenhuma tabela nova sem decisão.
5. **Seed:** reiniciar o Core não deve repor valores que Staff alterou, reativar versões retiradas ou duplicar instâncias. Usar o gerador de datas e horários da spec 018 para gerar partidas de novos horários dentro da janela normal e versões válidas para datas futuras.
6. **Segurança:** todas as mutações são Core/Staff, com sessão, CSRF e validação de papel. As rotas públicas de leitura e o Live Tracking continuam a funcionar, incluindo se outros serviços estiverem em baixo. Não escrever bases de outros serviços.
7. **Interface:** área Staff separada com secções Lines, Stops, Schedules e Calendar exceptions, seguindo design #48. Seleções reais do Core, formulários, validação e mensagens de erro. Sem dependências frontend novas previstas.

## Sequência

1. Aprovar requisitos, regras de vigência e desenho do modelo/contrato.
2. Criar migração e testes sobre uma base já existente; implementar operações transacionais e geração respeitando versões.
3. Implementar API Staff e contrato OpenAPI; validar autorização e inatividade.
4. Implementar UI administrativa e ligações ao catálogo público.
5. Ensaiar criar linha e paragens, compor percurso, adicionar partida e consultar horários públicos; editar/desativar versões futuras; verificar que o histórico e os dados persistem após reiniciar.

## Validação

`go vet ./...`, `go test -race ./...` no Core, testes de migração e concorrência; Vitest, lint e build no web. Testes de 401/403/CSRF e de referências inválidas, colisões de código/ordem, data e hora, vigência e persistência do seed. Verificar um caso com viagem histórica e alteração posterior, e testar em Chromium.

## Evidência

Registar migração e contrato, teste local/API/UI, resultado dos testes, log de IA e PR/CI quando autorizados.

## Critério de conclusão

Operações Staff aprovadas funcionam com dados reais, sem perder referências ou alterar históricos. As alterações ficam persistidas e são refletidas nas consultas de acordo com a vigência.

## Decisão posterior aprovada

Em 2026-12-09, ao rever o desenho, Rafael confirmou que a capacidade definida pelo Staff deve alimentar o cálculo de ocupação do Ticketing. O âmbito inclui a integração REST da capacidade da instância, cache e fallback (NM-08), mantendo a propriedade da ocupação no Ticketing e o histórico no Core.
