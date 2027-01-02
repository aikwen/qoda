require 'json'
require 'asciidoctor'
require 'rouge'

$stdout.sync = true

$stdin.set_encoding(Encoding::UTF_8)
$stdout.set_encoding(Encoding::UTF_8)

$stdin.each_line do |line|
  begin
    request = JSON.parse(line)

    options = {
      standalone: false,
      to_file: false,
      safe: :unsafe,
      attributes: {
        'source-highlighter' => 'rouge',
        'rouge-style' => 'github',
        'rouge-css' => 'class',
        'stem' => 'latexmath',
        'experimental' => '',
        'icons' => 'font',
        'showtitle' => ''
      }
    }

    base_dir = request.fetch('base_dir', '')

    unless base_dir.empty?
      options[:base_dir] = base_dir
    end

    html = Asciidoctor.convert(
      request.fetch('source'),
      options
    )

    response = {
      html: html,
      error: nil
    }
  rescue StandardError => e
    response = {
      html: '',
      error: e.message
    }
  end

  $stdout.puts(JSON.generate(response))
end