class CreateReleases < ActiveRecord::Migration[8.1]
  def change
    create_table :releases do |t|
      t.string :version, null: false
      t.text :changelog_md, null: false
      t.datetime :released_at, null: false

      t.timestamps
    end

    add_index :releases, :version, unique: true
    add_index :releases, :released_at
  end
end
