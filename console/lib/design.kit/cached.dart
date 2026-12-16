import 'package:material_ui/material_ui.dart';

class Cached<T> extends StatefulWidget {
  final T initial;
  final void Function(T value)? dispose;
  final Widget Function(
    BuildContext context,
    T value,
    void Function(T next) set,
  )
  builder;

  const Cached({
    super.key,
    required this.initial,
    required this.builder,
    this.dispose,
  });

  @override
  State<Cached<T>> createState() => _CachedState<T>(initial);
}

class _CachedState<T> extends State<Cached<T>> {
  T _value;

  _CachedState(this._value);

  @override
  void dispose() {
    widget.dispose?.call(_value);
    super.dispose();
  }

  void _setValue(T next) {
    if (!mounted) return;
    setState(() => _value = next);
  }

  @override
  Widget build(BuildContext context) {
    return widget.builder(context, _value, _setValue);
  }
}
