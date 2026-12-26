#include "router/router.hpp"

#include <httplib.h>

#include <stdexcept>

namespace intelligence::router {

namespace {

constexpr const char* address = "127.0.0.1";
constexpr const char* allowedOrigin = "http://127.0.0.1:12834";
constexpr const char* predictionsPath = "/predictions/get-all";
constexpr const char* jsonType = "application/json";
constexpr std::size_t maxBodyBytes = 1 << 20;
constexpr std::size_t workers = 4;
constexpr std::size_t maxWaitingRequests = 64;

void write(httplib::Response& response, const handler::Answer& answer) {
  response.status = answer.status;
  response.set_content(answer.body, jsonType);
}

}

Router::Router(handler::Handler& handler, int port) : handler_(handler), port_(port), server_(std::make_unique<httplib::Server>()) {
  server_->new_task_queue = [] { return new httplib::ThreadPool(workers, workers, maxWaitingRequests); };
  server_->set_payload_max_length(maxBodyBytes);
  server_->set_socket_options([](socket_t socket) {
#ifdef _WIN32
    httplib::set_socket_opt(socket, SOL_SOCKET, SO_EXCLUSIVEADDRUSE, 1);
#else
    httplib::set_socket_opt(socket, SOL_SOCKET, SO_REUSEADDR, 1);
#endif
  });
  server_->set_pre_routing_handler([](const httplib::Request& request, httplib::Response& response) {
    response.set_header("Access-Control-Allow-Origin", allowedOrigin);
    response.set_header("Vary", "Origin");
    if (request.get_header_value("Origin") != allowedOrigin) {
      write(response, handler::Handler::error(403, "only externalFacingServer can call this API"));
      return httplib::Server::HandlerResponse::Handled;
    }
    if (request.method == "OPTIONS") {
      response.status = 204;
      response.set_header("Access-Control-Allow-Methods", "POST");
      response.set_header("Access-Control-Allow-Headers", "Content-Type");
      return httplib::Server::HandlerResponse::Handled;
    }
    if (request.path != predictionsPath) {
      write(response, handler::Handler::error(404, "endpoint \"" + request.path + "\" does not exist"));
      return httplib::Server::HandlerResponse::Handled;
    }
    if (request.method != "POST") {
      write(response, handler::Handler::error(405, "method " + request.method + " is not allowed, use POST"));
      return httplib::Server::HandlerResponse::Handled;
    }
    return httplib::Server::HandlerResponse::Unhandled;
  });
  server_->set_exception_handler([](const httplib::Request&, httplib::Response& response, std::exception_ptr) { write(response, handler::Handler::error(500, "internal error")); });
  server_->set_error_handler([](const httplib::Request&, httplib::Response& response) {
    if (response.body.empty()) {
      write(response, handler::Handler::error(response.status, httplib::status_message(response.status)));
    }
  });
  server_->Post(predictionsPath, [this](const httplib::Request& request, httplib::Response& response) { write(response, handler_.getPredictions(request.body)); });
}

Router::~Router() = default;

int Router::listen() {
  if (port_ == 0) {
    port_ = server_->bind_to_any_port(address);
  } else if (!server_->bind_to_port(address, port_)) {
    port_ = -1;
  }
  if (port_ < 0) {
    throw std::runtime_error("the port is already used by another program");
  }
  return port_;
}

void Router::serve() {
  if (!server_->listen_after_bind()) {
    throw std::runtime_error("serving requests stopped unexpectedly");
  }
}

void Router::close() {
  server_->wait_until_ready();
  server_->stop();
}

}
