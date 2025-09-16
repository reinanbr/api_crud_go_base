package computerdatabase

import io.gatling.core.Predef._
import io.gatling.http.Predef._
import scala.concurrent.duration._

class ApiCrudLoadTest extends Simulation {

  // Configuração do protocolo HTTP
  val httpProtocol = http
    .baseUrl("http://localhost:8080") // URL base da API
    .acceptHeader("application/json")
    .contentTypeHeader("application/json")
    .acceptEncodingHeader("gzip, deflate")
    .userAgentHeader("Gatling Load Test")

  // Feeder para gerar usuários únicos
  val userFeeder = Iterator.from(1).map(i => Map(
    "username" -> s"user$i",
    "password" -> "password123"
  ))

  // Cenário de teste para registro de usuários
  val registerScenario = scenario("Register Users Load Test")
    .feed(userFeeder)
    .exec(
      http("Register User")
        .post("/register")
        .body(StringBody("""{"username": "${username}", "password": "${password}"}"""))
        .check(
          status.in(200, 201), // Aceita tanto 200 quanto 201
          responseTimeInMillis.lt(5000) // Tempo de resposta deve ser menor que 5 segundos
        )
    )

  // Cenário completo: registro + login + operações
  val completeScenario = scenario("Complete User Journey")
    .feed(userFeeder)
    .exec(
      // 1. Registrar usuário
      http("Register User")
        .post("/register")
        .body(StringBody("""{"username": "${username}", "password": "${password}"}"""))
        .check(
          status.in(200, 201),
          responseTimeInMillis.lt(5000)
        )
    )
    .pause(1) // Pausa de 1 segundo
    .exec(
      // 2. Fazer login para obter token
      http("Login User")
        .post("/login")
        .body(StringBody("""{"username": "${username}", "password": "${password}"}"""))
        .check(
          status.is(200),
          jsonPath("$.token").saveAs("authToken"),
          responseTimeInMillis.lt(3000)
        )
    )
    .pause(1)
    .exec(
      // 3. Verificar saldo
      http("Check Balance")
        .get("/balance")
        .header("Authorization", "Bearer ${authToken}")
        .check(
          status.is(200),
          responseTimeInMillis.lt(2000)
        )
    )
    .pause(1)
    .exec(
      // 4. Realizar uma venda (adicionar saldo)
      http("Sell Operation")
        .post("/sell")
        .header("Authorization", "Bearer ${authToken}")
        .body(StringBody("""{"amount": 100.0}"""))
        .check(
          status.is(200),
          responseTimeInMillis.lt(3000)
        )
    )
    .pause(1)
    .exec(
      // 5. Realizar uma compra
      http("Buy Operation")
        .post("/buy")
        .header("Authorization", "Bearer ${authToken}")
        .body(StringBody("""{"amount": 50.0}"""))
        .check(
          status.is(200),
          responseTimeInMillis.lt(3000)
        )
    )
    .pause(1)
    .exec(
      // 6. Verificar histórico de transações
      http("Get Transactions")
        .get("/transactions")
        .header("Authorization", "Bearer ${authToken}")
        .check(
          status.is(200),
          responseTimeInMillis.lt(2000)
        )
    )

  // Configuração da simulação principal - 10.000 registros em 30 segundos
  setUp(
    registerScenario.inject(
      rampUsers(10000).during(30.seconds) // 10.000 usuários em 30 segundos
    )
  ).protocols(httpProtocol)
   .assertions(
     global.responseTime.max.lt(10000), // Tempo de resposta máximo: 10 segundos
     global.responseTime.mean.lt(2000), // Tempo de resposta médio: 2 segundos
     global.successfulRequests.percent.gt(95) // Taxa de sucesso > 95%
   )

  // Configuração alternativa - cenário completo com menos usuários
  // Descomente as linhas abaixo e comente o setUp acima para testar o cenário completo
  /*
  setUp(
    completeScenario.inject(
      rampUsers(1000).during(60.seconds) // 1.000 usuários em 60 segundos para teste completo
    )
  ).protocols(httpProtocol)
   .assertions(
     global.responseTime.max.lt(15000),
     global.responseTime.mean.lt(3000),
     global.successfulRequests.percent.gt(90)
   )
  */
}
