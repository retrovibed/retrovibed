import 'dart:io';
import 'package:material_ui/material_ui.dart';
import 'decorations.dart' as _n;
import 'cause.dart';

class Causes {
  const Causes();

  Cause text(
    String text, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
    double? width = double.infinity,
  }) => Cause(
    child: LayoutBuilder(
      builder: (context, constraints) => SizedBox(
        width: constraints.hasBoundedWidth ? width : null,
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

  Cause unknown(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause unauthorized(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause maybe(Object? obj, {StackTrace? trace, void Function()? onTap}) {
    if (obj == null) return Cause.zero;
    if (obj is Cause) return obj;
    return unknown(obj, trace: trace ?? StackTrace.current, onTap: onTap);
  }

  Cause offline(
    SocketException obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = _n.Decoration.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    final _address = obj.address;
    final address = _address == null ? "" : "check ${_address.host}:${obj.port}.";
    return Cause(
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

  Cause dnsresolution(
    SocketException obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = _n.Decoration.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause connectivity(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause timeout(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause conflict(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause unavailable(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause serviceunavailable(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause paymentrequired(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause notallowed(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.info,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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

  Cause ratelimited(
    Object obj, {
    StackTrace? trace,
    void Function()? onTap,
    Widget? message,
    Color? color,
    BoxDecoration decoration = _n.Decoration.error,
    BorderRadius? borderRadius,
    EdgeInsetsGeometry? padding,
    EdgeInsetsGeometry? margin,
    BoxConstraints? constraints,
  }) {
    return Cause(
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
}
