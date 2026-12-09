class CollectionIndex {
  final String name;
  final List<String> fields;
  final bool unique;

  CollectionIndex({
    required this.name,
    required this.fields,
    this.unique = false,
  });

  factory CollectionIndex.fromJson(Map<String, dynamic> json) {
    final rawFields = json['fields'] as List<dynamic>? ?? [];
    return CollectionIndex(
      name: json['name'] ?? '',
      fields: rawFields.map((e) => e.toString()).toList(),
      unique: json['unique'] ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {'name': name, 'fields': fields, 'unique': unique};
  }
}
