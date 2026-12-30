import 'package:retrovibed/httpx.dart' as httpx;
import 'causes.dart';
import 'cause.dart';

class HttpErrors {
  const HttpErrors();

  Cause auto(Object obj, {StackTrace? trace, void Function()? onTap, double? width = double.infinity}) {
    const c = Causes();
    final t = trace ?? StackTrace.current;
    final code = httpx.ErrorsTest.statusCode(obj);
    switch (code) {
      case 400:
        return c.text("the request was rejected as invalid", trace: t, onTap: onTap, width: width);
      case 401:
      case 403:
        return c.unauthorized(obj, trace: t, onTap: onTap);
      case 402:
        return c.paymentrequired(obj, trace: t, onTap: onTap);
      case 404:
        return c.text("not found", trace: t, onTap: onTap, width: width);
      case 405:
        return c.notallowed(obj, trace: t, onTap: onTap);
      case 409:
        return c.conflict(obj, trace: t, onTap: onTap);
      case 429:
        return c.ratelimited(obj, trace: t, onTap: onTap);
      case 502:
      case 503:
      case 504:
        return c.serviceunavailable(obj, trace: t, onTap: onTap);
      default:
        return c.unknown(obj, trace: t, onTap: onTap);
    }
  }
}
