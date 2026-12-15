import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;

class Themed extends StatelessWidget {
  final Widget child;
  final Widget Function(BuildContext context, Widget? child)? builder;
  const Themed(this.child, {super.key, this.builder});

  @override
  Widget build(BuildContext context) {
    final btnstyle = ButtonStyle(
      mouseCursor: WidgetStateProperty.all(SystemMouseCursors.click),
    );
    return authn.DevelopmentScope(
      MaterialApp(
        debugShowCheckedModeBanner: false,
        darkTheme: ThemeData(
          brightness: Brightness.dark,
          hoverColor: ds.Defaults.defaults.highlight,
          iconButtonTheme: IconButtonThemeData(
            style: btnstyle,
          ),
          textButtonTheme: TextButtonThemeData(
            style: btnstyle,
          ),
          outlinedButtonTheme: OutlinedButtonThemeData(
            style: btnstyle,
          ),
          elevatedButtonTheme: ElevatedButtonThemeData(
            style: btnstyle,
          ),
          filledButtonTheme: FilledButtonThemeData(
            style: btnstyle,
          ),
          segmentedButtonTheme: SegmentedButtonThemeData(
            style: btnstyle,
          ),
          cardTheme: CardThemeData(margin: EdgeInsets.all(10.0)),
          inputDecorationTheme: InputDecorationTheme(
            focusColor: Colors.transparent,
          ),
          popupMenuTheme: PopupMenuThemeData(
            mouseCursor: WidgetStateProperty.all(SystemMouseCursors.click),
          ),
          listTileTheme: ListTileThemeData(
            mouseCursor: WidgetStateProperty.all(SystemMouseCursors.click),
          ),
          sliderTheme: SliderThemeData(
            overlayShape: SliderComponentShape.noOverlay,
          ),
        ),
        themeMode: ThemeMode.dark,
        builder: builder,
        home: Material(
          child: SafeArea(child: child),
        ),
      ),
    );
  }
}
