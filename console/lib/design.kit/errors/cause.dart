import 'dart:io';
import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import '../theme.defaults.dart' as theming;
import '../typography/copyable.dart' show Copyable;
import 'decorations.dart' as _n;

class Cause extends StatelessWidget {
  static const zero = const Cause(child: const SizedBox(), trace: StackTrace.empty);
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

  const Cause({
    super.key,
    required this.child,
    required this.trace,
    this.cause,
    this.onTap,
    this.color,
    this.borderRadius,
    this.decoration = _n.Decoration.error,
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
        content: _Diagnostic(cause: cause, trace: trace),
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
    final zero = this == Cause.zero;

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

class _Diagnostic extends StatelessWidget {
  final Object? cause;
  final StackTrace trace;

  const _Diagnostic({required this.cause, required this.trace});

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
