/// <reference types="tree-sitter-cli/dsl" />

module.exports = grammar({
  name: "bazic",

  extras: ($) => [/\s/, $.line_comment, $.block_comment],

  rules: {
    source_file: ($) => repeat($._declaration),

    line_comment: (_) => token(seq("//", /.*/)),
    block_comment: (_) => token(seq("/*", /[^*]*\*+([^/*][^*]*\*+)*/, "/")),

    _declaration: ($) =>
      choice(
        $.package_declaration,
        $.import_declaration,
        $.function_declaration,
        $.struct_declaration,
        $.enum_declaration,
        $.let_statement
      ),

    package_declaration: ($) => seq("package", $.identifier, optional(";")),
    import_declaration: ($) => seq("import", $.string_literal, optional(seq("as", $.identifier)), optional(";")),

    function_declaration: ($) =>
      seq(
        optional("pub"),
        optional("async"),
        "fn",
        field("name", $.identifier),
        $.parameter_list,
        optional(seq(":", $.type)),
        $.block
      ),

    parameter_list: ($) => seq("(", commaSep($.parameter), ")"),
    parameter: ($) => seq(field("name", $.identifier), ":", field("type", $.type)),

    struct_declaration: ($) =>
      seq(
        optional("pub"),
        "struct",
        field("name", $.identifier),
        "{",
        repeat(seq($.identifier, ":", $.type, optional(";"))),
        "}"
      ),

    enum_declaration: ($) =>
      seq(optional("pub"), "enum", field("name", $.identifier), "{", commaSep($.identifier), "}"),

    block: ($) => seq("{", repeat($._statement), "}"),

    _statement: ($) =>
      choice(
        $.let_statement,
        $.return_statement,
        $.if_statement,
        $.while_statement,
        $.for_statement,
        $.expression_statement
      ),

    let_statement: ($) =>
      seq("let", $.identifier, optional(seq(":", $.type)), "=", $._expression, optional(";")),

    return_statement: ($) => seq("return", optional($._expression), optional(";")),
    if_statement: ($) => seq("if", $._expression, $.block, optional(seq("else", choice($.if_statement, $.block)))),
    while_statement: ($) => seq("while", $._expression, $.block),
    for_statement: ($) => seq("for", $.identifier, "in", $._expression, $.block),
    expression_statement: ($) => seq($._expression, optional(";")),

    _expression: ($) =>
      choice(
        $.identifier,
        $.number_literal,
        $.string_literal,
        $.boolean_literal,
        $.call_expression,
        $.binary_expression
      ),

    call_expression: ($) => prec(2, seq($.identifier, "(", commaSep($._expression), ")")),
    binary_expression: ($) =>
      prec.left(
        1,
        seq($._expression, choice("+", "-", "*", "/", "==", "!=", "<", ">", "<=", ">=", "&&", "||"), $._expression)
      ),

    type: ($) => choice("int", "float", "bool", "string", "void", "any", $.identifier, seq("[]", $.type)),
    boolean_literal: (_) => choice("true", "false"),
    number_literal: (_) => /\d+(\.\d+)?/,
    string_literal: (_) => seq('"', repeat(choice(/[^"\\]+/, /\\./)), '"'),
    identifier: (_) => /[a-zA-Z_][a-zA-Z0-9_]*/,
  },
});

function commaSep(rule) {
  return optional(seq(rule, repeat(seq(",", rule)), optional(",")));
}
