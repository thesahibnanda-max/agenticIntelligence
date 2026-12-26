#pragma once

#include <memory>

#include "handler/handler.hpp"

namespace httplib {
class Server;
}

namespace intelligence::router {

class Router {
 public:
  Router(handler::Handler& handler, int port);
  ~Router();

  int listen();
  void serve();
  void close();

 private:
  handler::Handler& handler_;
  int port_;
  std::unique_ptr<httplib::Server> server_;
};

}
