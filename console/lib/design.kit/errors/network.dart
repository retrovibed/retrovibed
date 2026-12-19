import 'dart:async';
import 'dart:io';

final EDNSRESOLUTION = -2;
final ECONNREFUSED = 111;
final ENOROUTE = 113;
final EINVAL = 22;

class NetworkErrors {
  const NetworkErrors();

  bool offline(Object obj) {
    return obj is SocketException &&
        (obj.osError?.errorCode == ECONNREFUSED ||
            obj.osError?.errorCode == ENOROUTE ||
            obj.osError?.errorCode == EINVAL);
  }

  bool connectivity(Object obj) {
    if (obj is HandshakeException) return true;
    return false;
  }

  bool dnsresolution(Object obj) {
    return obj is SocketException && (obj.osError?.errorCode == EDNSRESOLUTION);
  }

  bool timeout(Object obj) {
    return obj is TimeoutException;
  }

  bool websocketclosed(Object obj) {
    return obj is WebSocketException;
  }

  bool socketclosed(Object obj) {
    return obj is SocketException && obj.message == 'Reading from a closed socket';
  }
}
