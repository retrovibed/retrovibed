import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/billing/api.scope.dart';
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.scope.dart';

// memoizes the attribution token of the signed in identity.
class AttributionCache extends StatefulWidget {
  final Widget child;

  const AttributionCache(this.child, {Key? key}) : super(key: key);

  static _AttributionCache of(BuildContext context) {
    return context.findAncestorStateOfType<_AttributionCache>() ?? _AttributionCache();
  }

  static Future<String> token(BuildContext context) {
    return of(context)._token();
  }

  @override
  State<AttributionCache> createState() => _AttributionCache();
}

class _AttributionCache extends State<AttributionCache> {
  String? _attribution;

  Future<String> _token() {
    return httpx
        .withRetry(
          () => context.apibilling.attribution(options: [context.session.request]),
        )
        .then((v) => _attribution ??= v.token);
  }

  @override
  Widget build(BuildContext context) {
    return widget.child;
  }
}
