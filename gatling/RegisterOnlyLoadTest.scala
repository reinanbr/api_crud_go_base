package computerdatabase

import io.gatling.core.Predef._
import io.gatling.http.Predef._
import scala.concurrent.duration._

class RegisterOnlyLoadTest extends Simulation {

  // Configuração do protocolo HTTP
  val httpProtocol = http
    .baseUrl("http://localhost:8080")
    .acceptHeader("application/json")
    .contentTypeHeader("application/json")
    .acceptEncodingHeader("gzip, deflate")
    .userAgentHeader("Gatling Register Test")

  // Feeder para gerar 10.000 usuários únicos
  val userFeeder = Iterator.from(1).map(i => Map(
    "username" -> s"testuser$i",
    "password" -> "testpass123"
  ))

  // Cenário simples: apenas registro
  val registerOnlyScenario = scenario("Register 10K Users")
    .feed(userFeeder)
    .exec(
      http("POST /register")
        .post("/register")
        .body(StringBody("""{"username": "${username}", "password": "${password}"}"""))
        .check(
          status.in(200, 201),
          responseTimeInMillis.lt(10000) // Máximo 10 segundos por requisição
        )
    )

  // Configuração da simulação - exatamente como solicitado
  setUp(
    registerOnlyScenario.inject(
      rampUsers(10000).during(30.seconds) // 10.000 usuários em 30 segundos
    )
  ).protocols(httpProtocol)
   .assertions(
     global.responseTime.max.lt(15000), // Tempo máximo: 15 segundos
     global.responseTime.mean.lt(5000), // Tempo médio: 5 segundos
     global.responseTime.percentile3.lt(8000), // 95º percentil: 8 segundos
     global.successfulRequests.percent.gt(95), // Taxa de sucesso > 95%
     global.failedRequests.count.lt(500) // Menos de 500 falhas
   )
}
