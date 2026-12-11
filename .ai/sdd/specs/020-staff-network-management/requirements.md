# Requisitos — Gestão da rede e horários por Staff

Plano aprovado por Rafael em 2026-12-09, incluindo preservação das instâncias publicadas. Proposta de requisitos para a issue #86.

## Rastreabilidade

| ID | Requisito do projeto |
|---|---|
| NM-01 | P7, MI-05, NFR4, NFR6 |
| NM-02 | FR2, FR3, MI-07 |
| NM-03 | FR2, FR4, AM-02, MI-07 |
| NM-04 | FR4, AM-01, AM-02, MI-07, MI-09 |
| NM-05 | FR4, AM-01, MI-07 |
| NM-06 | FR4, AM-02, MI-07, NFR1 |
| NM-07 | NFR2, NFR8, design #48 |
| NM-08 | FR15–FR17, AM-06, NFR1, NFR2, NFR3 |

## Requisitos funcionais

### NM-01 — Acesso e propriedade

- A área de gestão e todos os pedidos administrativos exigem sessão e papel STAFF no Core; mutações exigem proteção CSRF. Visitantes e passageiros não podem consultar dados administrativos nem escrever.
- São usadas apenas tabelas do Core. As consultas públicas da rede, horários e viagens mantêm IN-02 e não dependem dos outros serviços.
- **Aceitação:** Staff consegue operar; visitante recebe 401 e passageiro recebe 403 nas rotas administrativas; pedidos inválidos não alteram a base.

### NM-02 — Linhas e paragens

- Staff pode listar, criar e editar uma linha e uma paragem, com IDs estáveis e códigos únicos. A linha possui nome, cor e estado de atividade. A paragem possui nome, zona, coordenadas opcionais e estado de atividade necessário à gestão.
- Validar campos obrigatórios, códigos duplicados, formato da cor e intervalos de coordenadas. O código de um registo criado mantém-se estável.
- Inativar não elimina registos. A retirada de uma paragem exige uma composição válida das linhas que a utilizam; referências históricas continuam acessíveis.
- **Aceitação:** criar linha/paragem, editar metadados, rejeitar código duplicado e entradas inválidas; inativar um registo que pode ser retirado e provar que os seus IDs e referências anteriores permanecem.

### NM-03 — Sequência de paragens de uma linha

- Staff pode definir uma sequência ordenada e modificar a composição para o serviço futuro. Cada entrada usa uma paragem real e ativa quando entra em vigor, com tempo de percurso ao longo da sequência necessário à geração de horários. Podem existir ocorrências distintas da mesma paragem (ordem inequívoca).
- O primeiro ponto é a referência temporal zero; os intervalos seguintes são positivos. A geração mantém o sentido OUTBOUND e INBOUND conforme as regras atuais da rede. A composição tem pelo menos duas ocorrências para servir uma partida.
- As versões anteriores da composição e as ocorrências de paragem das viagens materializadas são preservadas. A vigência de uma composição alterada é posterior à última data publicada da linha afetada, e essa data é comunicada à UI.
- **Aceitação:** definir uma sequência, consultar paragens pela ordem, alterar para o serviço futuro e verificar que uma viagem materializada conserva a sequência, estimativas e estado anteriores.

### NM-04 — Horários recorrentes

- Staff pode listar, criar, editar e desativar partidas recorrentes: linha, tipo de dia, hora de partida em Europe/Lisbon, sentido e capacidade positiva. O modelo trip_template/trip_instance é mantido.
- Um novo horário entra em vigor na data selecionada, a partir de hoje, quando não colide com outro horário da definição válida. Alterar ou desativar um horário existente cria uma versão para serviço futuro. A data de vigência deve ser posterior à última data materializada da versão afetada; a UI informa o primeiro dia elegível.
- Não alterar o estado, capacidade, hora de partida ou identidade das instâncias já publicadas. A geração de novas datas usa a definição válida na data de serviço, com horas das ocorrências em UTC.
- **Aceitação:** criar partida para uma data elegível, consultar o horário público, modificar/desativar um horário e simular geração posterior. Confirmar ausência de duplicados, consistência da hora por fuso e preservação de instâncias e perturbações antigas.

### NM-05 — Exceções de calendário

- Staff pode consultar, adicionar e editar uma exceção (data de serviço, day type existente e motivo) ou retirar uma exceção ainda não usada, conservando o registo.
- Uma data já materializada não pode ser alterada retroativamente. O gerador utiliza a exceção válida na data quando cria as futuras instâncias.
- **Aceitação:** configurar data futura ainda não materializada com tipo diferente do calendário normal, gerar serviço e verificar as partidas correspondentes; rejeitar alteração a uma data publicada.

### NM-06 — Persistência, seed e histórico

- A migração preserva IDs e todos os dados de bases existentes. Versões e inatividade são representadas de modo explícito, sem apagar registos de negócio, e documentadas em Dados_Seed após aprovação do desenho.
- O seed deixa de poder repor/reativar definições alteradas por Staff. Reexecutar o seed e reiniciar o Core preserva as alterações e não recria partidas duplicadas. Gerar dados de novas partidas na janela normal de serviço quando elegível, com ocorrências de paragem completas.
- As instâncias já materializadas ficam imutáveis perante manutenção administrativa (IDs, partida, sequência, horários planeados/estimados e estado operacional). As alterações operacionais dessas instâncias usam a gestão de perturbações.
- **Aceitação:** migrar e gerar numa base existente, criar/editar atributos, definir e versionar percurso/partida; reiniciar e verificar persistência, histórico de viagem e calendário, sem duplicados.

### NM-07 — Área Staff e erros

- Área separada, acessível pelo menu Staff, tem secções Lines, Stops, Schedules e Calendar exceptions. Formulários usam os recursos reais, informam conflitos, vigência e indisponibilidade, permitem retentar e reconsultar após guardar.
- Seguir design #48, estados em texto e horas locais. Testes cobrem autorização, validação, versionamento, persistência, seed, API e UI.
- **Aceitação:** em Chromium Staff cria linha e paragens, atribui sequência e uma partida, consulta os dados públicos e observa a vigência; visitante/passageiro não pode operar.

### NM-08 — Capacidade da instância no Ticketing

Complemento aprovado por Rafael em 2026-12-09 após se identificar a diferença entre a capacidade guardada no Core e a capacidade predefinida usada pelo Ticketing.

- A lotação definida no horário é apresentada como capacidade máxima da instância criada a partir dessa versão. Alterações administrativas a horários futuros não alteram a lotação das instâncias já materializadas.
- O Ticketing usa a capacidade confirmada pelo Core através de REST como base para o seu cálculo de ocupação, preservando a contagem de validações aceites e ajustes. Quando a capacidade confirmada não estiver disponível, reutiliza dados persistidos/cache e o fallback configurado existente para casos sem informação.
- O acesso à capacidade não altera a idempotência das validações nem cria dependências de arranque. Os resultados continuam disponíveis de forma degradada quando Core ou Ticketing falham.
- **Aceitação:** criar uma partida com capacidade diferente da predefinida, verificar máxima/lugares livres na WebApp e no Ticketing antes e depois de uma validação aceite; repetir a validação sem novo efeito, alterar a definição futura e confirmar que a instância anterior conserva a capacidade; testar cache e fallback com Core indisponível.

## Limites

Manutenção administrativa da rede e dos horários. As operações de atrasos, cancelamentos e desvios para instâncias publicadas pertencem à #82/#22. A integração de capacidade NM-08 utiliza REST e o cache do próprio Ticketing, sem o Core escrever tabelas de outro serviço. Notification mantém a sua fronteira atual.

## Evidência

Testes Core com deteção de corridas, migração de base anterior, teste de geração/seed, Vitest, lint/build e validação local. OpenAPI, Dados_Seed, log IA e PR/CI quando autorizados.
