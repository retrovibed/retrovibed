import 'package:flutter/gestures.dart' as gestures;
import 'package:material_ui/material_ui.dart' as material;
import '../theme.defaults.dart';
import './overlay.dart';

class _Overlays {
  const _Overlays();

  material.Widget icon(
    material.BuildContext context, {
    required material.Widget content,
    material.Widget icon = const material.Icon(material.Icons.play_circle_filled),
  }) {
    final defaults = Defaults.of(context);
    return material.Container(
      child: material.Stack(
        children: [
          content,
          material.Center(
            child: material.IconTheme(
              data: material.IconThemeData(
                size: 64,
                color: (material.Theme.of(context).iconTheme.color ?? material.Colors.white).withValues(
                  alpha: defaults.highlight.a,
                ),
              ),
              child: icon,
            ),
          ),
        ],
      ),
    );
  }
}

class Hover extends material.StatefulWidget {
  static const overlays = _Overlays();
  static const _zero = const material.SizedBox();
  static const _touch = {gestures.PointerDeviceKind.touch, gestures.PointerDeviceKind.stylus};
  // shared default for callers without a notifier. Hover only reads it; never write to it or every default Hover reveals.
  static final never = material.ValueNotifier(false);
  final material.Widget child;
  final material.Widget overlay;
  final material.ValueNotifier<bool> notifier;
  final material.Clip clipBehavior;
  final material.BorderRadiusGeometry borderRadius;

  Hover(
    this.child, {
    super.key,
    required this.overlay,
    material.ValueNotifier<bool>? notifier,
    this.clipBehavior = material.Clip.none,
    this.borderRadius = material.BorderRadius.zero,
  }) : notifier = notifier ?? never;

  @override
  material.State<Hover> createState() => _HoverState();
}

class _HoverState extends material.State<Hover> {
  // hovered by mouse or revealed by touch; kept separate from widget.notifier which the caller owns.
  final _hovered = material.ValueNotifier(false);

  bool get _active => _hovered.value || widget.notifier.value;

  @override
  void initState() {
    super.initState();
    _hovered.addListener(_rebuild);
    widget.notifier.addListener(_rebuild);
  }

  @override
  void didUpdateWidget(Hover old) {
    super.didUpdateWidget(old);
    if (identical(old.notifier, widget.notifier)) return;
    old.notifier.removeListener(_rebuild);
    widget.notifier.addListener(_rebuild);
  }

  @override
  void dispose() {
    _hovered.removeListener(_rebuild);
    widget.notifier.removeListener(_rebuild);
    _hovered.dispose();
    super.dispose();
  }

  void _rebuild() {
    if (!mounted) return;
    setState(() {});
  }

  @override
  material.Widget build(material.BuildContext context) {
    final active = _active;
    return material.TapRegion(
      onTapOutside: (_) => _hovered.value = false,
      child: material.GestureDetector(
        behavior: material.HitTestBehavior.opaque,
        supportedDevices: Hover._touch,
        // once revealed the detector drops out of the gesture arena so the next tap reaches the parent.
        onTap: active ? null : () => _hovered.value = true,
        child: material.MouseRegion(
          onEnter: (e) {
            if (e.kind == gestures.PointerDeviceKind.mouse) _hovered.value = true;
          },
          onExit: (e) {
            if (e.kind == gestures.PointerDeviceKind.mouse) _hovered.value = false;
          },
          child: material.ClipRRect(
            clipBehavior: widget.clipBehavior,
            borderRadius: widget.borderRadius,
            child: Overlay(
              active ? material.Opacity(opacity: 0.05, child: widget.child) : widget.child,
              overlay: active ? widget.overlay : Hover._zero,
            ),
          ),
        ),
      ),
    );
  }
}
