import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/windowx.dart';
import 'identity.dart';

class Hamburger extends StatefulWidget {
  final WindowManagerX windowManager;
  Hamburger({super.key, WindowManagerX? windowManager}) : windowManager = windowManager ?? windowx;

  @override
  State<Hamburger> createState() => _HamburgerState();
}

class _HamburgerState extends State<Hamburger> {
  // the menu panel shrinks to its widest item, so every row carries this width.
  static const double _width = 168;

  bool _maximized = false;
  late final WindowEventsX _events = WindowEventsX(
    onMaximize: onWindowMaximize,
    onUnmaximize: onWindowUnmaximize,
  );

  @override
  void initState() {
    super.initState();
    widget.windowManager.addListener(_events);
    widget.windowManager.isMaximized().then((v) => setState(() => _maximized = v)).catchError((cause) {
      print("failed to read initial maximized state ${cause}");
    });
  }

  @override
  void dispose() {
    widget.windowManager.removeListener(_events);
    super.dispose();
  }

  void onWindowMaximize() {
    if (mounted) setState(() => _maximized = true);
  }

  void onWindowUnmaximize() {
    if (mounted) setState(() => _maximized = false);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    // the icon gap of a menu item, which is 12 adjusted by the ambient density (8 on desktop's compact).
    final double gap = math.max(4, 12 + theme.visualDensity.horizontal * 2);

    return Theme(
      data: theme.copyWith(
        outlinedButtonTheme: OutlinedButtonThemeData(
          style: theme.menuButtonTheme.style,
        ),
      ),
      child: MenuAnchor(
        menuChildren: [
          SizedBox(width: _width),
          // a hovered item takes focus, and an item losing focus closes the menu's child menus, which is the login entry's.
          MenuItemButton(
            requestFocusOnHover: false,
            leadingIcon: Icon(_maximized ? Icons.fullscreen_exit : Icons.fullscreen),
            onPressed: () => _maximized ? widget.windowManager.unmaximize() : widget.windowManager.maximize(),
            child: Text(_maximized ? "Minimize" : "Maximize"),
          ),
          MenuItemButton(
            requestFocusOnHover: false,
            leadingIcon: Icon(Icons.help),
            onPressed: () => ds.HelpScope.of(context)?.toggle(),
            child: Tooltip(message: "shortcut (alt+?)", child: Text("Help")),
          ),
          Identity(
            context,
            gap: gap,
            constraints: BoxConstraints.tightFor(width: _width, height: kMinInteractiveDimension),
          ),
          MenuItemButton(
            requestFocusOnHover: false,
            leadingIcon: Icon(Icons.close),
            onPressed: () => widget.windowManager.close(),
            child: Text("Quit"),
          ),
        ],
        builder: (context, controller, _) => IconButton(
          tooltip: "menu",
          // the menu opens at the button's bottom edge, which should be the tab bar's, so the button is as tall as it.
          style: IconButton.styleFrom(
            minimumSize: Size.square(kTextTabBarHeight),
            visualDensity: VisualDensity.standard,
            shape: const RoundedRectangleBorder(borderRadius: BorderRadius.zero),
          ),
          icon: const Icon(Icons.menu, size: 24.0),
          onPressed: () => controller.isOpen ? controller.close() : controller.open(),
        ),
      ),
    );
  }
}
