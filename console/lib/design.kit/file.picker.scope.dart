import 'package:material_ui/material_ui.dart';
import 'file.drop.well.dart';

typedef FnFilePicker =
    Future<FilesEvent> Function({
      List<String> mimetypes,
      List<String> extensions,
    });

// the file picker opened by the FileDropWells below it.
class ScopeFilePicker extends InheritedWidget {
  static const ScopeFilePicker real = ScopeFilePicker(SizedBox());
  final FnFilePicker pick;

  const ScopeFilePicker(Widget child, {super.key, this.pick = FileDropWell.files}) : super(child: child);

  @override
  bool updateShouldNotify(ScopeFilePicker old) => false;
}

extension FilePickerContext on BuildContext {
  // the nearest ScopeFilePicker, or the real picker. not a dependency of the calling widget, so its
  // legal from initState and callbacks.
  FnFilePicker get filepicker => (getInheritedWidgetOfExactType<ScopeFilePicker>() ?? ScopeFilePicker.real).pick;
}
