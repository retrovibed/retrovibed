import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import '../empty.dart';
import '../key.press.aware.dart';
import '../cached.dart';

class Overlay extends StatelessWidget {
  final Widget child;
  final Widget overlay;
  final AlignmentGeometry alignment;
  final BorderRadius borderRadius;

  const Overlay(
    this.child, {
    super.key,
    this.overlay = const SizedBox(),
    this.alignment = Alignment.center,
    this.borderRadius = BorderRadius.zero,
  });

  factory Overlay.tappable(
    Widget child, {
    Key? key,
    Widget overlay = Empty,
    AlignmentGeometry alignment = Alignment.center,
    BorderRadius borderRadius = BorderRadius.zero,
    required Function()? onTap,
  }) {
    return Overlay(
      InkWell(onTap: onTap, child: child),
      key: key,
      alignment: alignment,
      overlay: overlay,
      borderRadius: borderRadius,
    );
  }

  static Widget keypress(
    Widget child,
    Widget overlay, {
    Key? key,
    AlignmentGeometry alignment = Alignment.center,
    BorderRadius borderRadius = BorderRadius.zero,
    LogicalKeyboardKey keypress = LogicalKeyboardKey.f5,
  }) {
    return Cached<Widget>(
      initial: Empty,
      builder: (context, current, replace) {
        return KeyPressAware(
          keys: {keypress},
          Overlay(
            child,
            key: key,
            alignment: alignment,
            overlay: current,
            borderRadius: borderRadius,
          ),
          onPress: () async {
            replace(
              identical(current, Empty) ? overlay : Empty,
            );
          },
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    return ClipRRect(
      borderRadius: borderRadius,
      child: Stack(
        fit: StackFit.passthrough,
        alignment: alignment,
        children: [child, overlay],
      ),
    );
  }
}
