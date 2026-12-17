import 'dart:async';
import 'dart:io';
import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/httpx.dart' as httpx;
import './screens.dart' as screens;
import './theme.defaults.dart' as theming;
import './typography/copyable.dart' show Copyable;

final EDNSRESOLUTION = -2;
final ECONNREFUSED = 111;
final ENOROUTE = 113;
final EINVAL = 22;

class ErrorTests {
  static bool offline(Object obj) {
    return obj is SocketException &&
        (obj.osError?.errorCode == ECONNREFUSED ||
            obj.osError?.errorCode == ENOROUTE ||
            obj.osError?.errorCode == EINVAL);
  }

  static bool connectivity(Object obj) {
    if (obj is HandshakeException) return true;
    return false;
  }

  static bool dnsresolution(Object obj) {
    return obj is SocketException && (obj.osError?.errorCode == EDNSRESOLUTION);
  }

  static bool timeout(Object obj) {
    return obj is TimeoutException;
  }

  static bool websocketclosed(Object obj) {
    return obj is WebSocketException;
  }

  static bool socketclosed(Object obj) {
    return obj is SocketException && obj.message == 'Reading from a closed socket';
  }
}

class ErrorBoundary extends StatefulWidget {
  final Widget child;
  final AlignmentGeometry alignment;

  const ErrorBoundary(
    this.child, {
    super.key,
    this.alignment = Alignment.center,
  });

  static ErrorBoundaryState? of(BuildContext context) {
    return context.findAncestorStateOfType<ErrorBoundaryState>();
  }

  @override
  State<StatefulWidget> createState() => ErrorBoundaryState();
}

class ErrorBoundaryState extends State<ErrorBoundary> {
  Error? cause;

  void onError(Error err) {
    setState(() {
      cause = err;
    });
  }

  void reset() {
    setState(() {
      cause = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    return screens.Overlay.tappable(
      widget.child,
      overlay: cause ?? const SizedBox(),
      alignment: widget.alignment,
      onTap: cause != null ? reset : null,
    );
  }
}

abstract class ErrorDecorations {
  static const error = BoxDecoration(color: theming.Defaults.kDanger);
  static const info = BoxDecoration(color: theming.Defaults.kOpaque);
  static const transparent = BoxDecoration(color: Colors.transparent);
}

class Error extends StatelessWidget {
  static const zero = const Error(child: const SizedBox(), trace: StackTrace.empty);
  final Object? cause;
  final StackTrace trace;
  final Widget child;
  final void Function()? onTap;
  final Color? color;
  final BorderRadius? borderRadius;
  final BoxDecoration decoration;
  final EdgeInsetsGeometry? padding;
  final EdgeInsetsGeometry? margin;
  final BoxConstraints? constraints;

  const Error({
    super.key,
    required this.child,
    required this.trace,
    this.cause,
    this.onTap,
    this.color,
    this.borderRadius,
    this.decoration = ErrorDecorations.error,
    this.padding,
    this.margin,
    this.constraints,
  });

  @override
  StatelessElement createElement() {
    final printerr = (Object? cause, StackTrace trace) {
      if (Platform.environment.containsKey('FLUTTER_TEST')) {
        return;
      }

      if (cause == null) {
        return;
      }

      debugPrint(diagnosticText(cause, trace));
    };

    printerr(this.cause, this.trace);
    return super.createElement();
  }

  static Error text(
    String text, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) => Error(
    child: LayoutBuilder(
      builder: (context, constraints) => SizedBox(
        width: constraints.hasBoundedWidth ? double.infinity : null,
        child: Text(
          text,
          textAlign: TextAlign.center,
        ),
      ),
    ),
    trace: trace ?? StackTrace.current,
    onTap: onTap,
    color: color,
    decoration: decoration,
    borderRadius: borderRadius,
    padding: padding,
    margin: margin,
    constraints: constraints,
  );

  static Error unknown(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: Text(
        "an unexpected problem has occurred",
        overflow: TextOverflow.ellipsis,
      ),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error unauthorized(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("you lack sufficient permissions"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error maybeErr(Object? obj, {StackTrace? trace, void Function()? onTap}) {
    if (obj == null) return Error.zero;
    if (obj is Error) return obj;
    return unknown(obj, trace: trace ?? StackTrace.current, onTap: onTap);
  }

  static Error offline(
    SocketException obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    final _address = obj.address;
    final address = _address == null ? "" : "check ${_address.host}:${obj.port}.";
    return Error(
      child: SelectableText(
        "unable to connect to daemon, is it running? ${address}",
      ),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error dnsresolution(
    SocketException obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: SelectableText(
        "unable to resolve hostname: ${obj.message}",
      ),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error connectivity(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: SelectableText(
        "unable to connect, seems like there is a general connectivity issue impacting the destination.",
      ),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error timeout(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: Text(
        "timeout error: unable to complete within the expected timeframe",
      ),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error conflict(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("a conflict occurred, the resource may already exist"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error unavailable(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("not supported on this device"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error serviceunavailable(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("service unavailable, please try again shortly"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error paymentrequired(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("this feature requires an upgraded plan"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error notallowed(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("content not available with guest account"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  static Error ratelimited(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = ErrorDecorations.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Error(
      child: message ?? Text("you're currently rate limited try again later"),
      cause: obj,
      trace: trace ?? StackTrace.current,
      onTap: onTap,
      color: color,
      decoration: decoration,
      borderRadius: borderRadius,
      padding: padding,
      margin: margin,
      constraints: constraints,
    );
  }

  // pushes the error to the nearest boundary widget.
  static Future<T> Function(Object obj) boundary<T, Y>(
    BuildContext context,
    T result,
    Error Function(Y, {void Function()? onTap}) onErr,
  ) {
    return (Object e) {
      final b = ErrorBoundary.of(context);
      final d = onErr(e as Y, onTap: b?.reset);
      b?.onError(d);
      return Future.value(result);
    };
  }

  static String diagnosticText(Object? cause, [StackTrace? trace]) {
    if (cause is http.Response) {
      final r = cause;
      return [
        'Status: ${r.statusCode}',
        if (r.request?.url != null) 'URL: ${r.request!.url}',
        if (r.body.isNotEmpty) r.body,
        if (trace != null) trace.toString(),
      ].join('\n\n');
    }

    if (cause is HttpClientResponse) {
      final r = cause;
      return [
        'Status: ${r.statusCode} ${r.reasonPhrase}',
        if (trace != null) trace.toString(),
      ].join('\n\n');
    }

    return [cause.toString(), if (trace != null) trace.toString()].join('\n\n');
  }

  void _showCauseDialog(BuildContext context) {
    showDialog(
      context: context,
      builder: (_) => AlertDialog(
        title: const Text('Error Details'),
        content: _ErrorDiagnostic(cause: cause, trace: trace),
        actionsAlignment: MainAxisAlignment.spaceBetween,
        actions: [
          TextButton(
            onPressed: () => Copyable.copy(diagnosticText(cause, trace))()
                .then(
                  (_) => ScaffoldMessenger.of(
                    context,
                  ).showSnackBar(const SnackBar(content: Text('Error details copied'))),
                )
                .catchError(
                  (e) => ScaffoldMessenger.of(
                    context,
                  ).showSnackBar(const SnackBar(content: Text('Failed to copy error details'))),
                ),
            child: const Text('Copy'),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: const Text('Close'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final defaults = theming.Defaults.of(context);
    final zero = this == Error.zero;

    if (zero) return const SizedBox();

    return MouseRegion(
      cursor: SystemMouseCursors.click,
      child: Listener(
        onPointerUp: onTap != null ? (_) => onTap!() : null,
        child: Container(
          alignment: Alignment.center,
          padding: padding,
          margin: margin,
          constraints: constraints,
          decoration: decoration.copyWith(
            color: color ?? decoration.color,
            borderRadius: borderRadius ?? decoration.borderRadius ?? defaults.borderRadius,
          ),
          child: SelectionArea(
            child: GestureDetector(
              onLongPress: cause != null ? () => _showCauseDialog(context) : null,
              child: child,
            ),
          ),
        ),
      ),
    );
  }
}

class Errors {
  static Error httpauto(Object obj, {StackTrace? trace, void Function()? onTap}) {
    final t = trace ?? StackTrace.current;
    final code = httpx.ErrorsTest.statusCode(obj);
    switch (code) {
      case 401:
      case 403:
        return Error.unauthorized(obj, trace: t, onTap: onTap);
      case 402:
        return Error.paymentrequired(obj, trace: t, onTap: onTap);
      case 404:
        return Error.text("not found", trace: t, onTap: onTap);
      case 405:
        return Error.notallowed(obj, trace: t, onTap: onTap);
      case 409:
        return Error.conflict(obj, trace: t, onTap: onTap);
      case 429:
        return Error.ratelimited(obj, trace: t, onTap: onTap);
      case 502:
      case 503:
      case 504:
        return Error.serviceunavailable(obj, trace: t, onTap: onTap);
      default:
        return Error.unknown(obj, trace: t, onTap: onTap);
    }
  }
}

class _ErrorDiagnostic extends StatelessWidget {
  final Object? cause;
  final StackTrace trace;

  const _ErrorDiagnostic({required this.cause, required this.trace});

  @override
  Widget build(BuildContext context) {
    if (cause is http.Response) {
      final r = cause as http.Response;
      return SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            SelectableText('Status: ${r.statusCode}'),
            if (r.request?.url != null) SelectableText('URL: ${r.request!.url}'),
            if (r.body.isNotEmpty) SelectableText(r.body),
            const SizedBox(height: 8),
            SelectableText(trace.toString()),
          ],
        ),
      );
    }

    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          SelectableText(cause.toString()),
          const SizedBox(height: 8),
          SelectableText(trace.toString()),
        ],
      ),
    );
  }
}
