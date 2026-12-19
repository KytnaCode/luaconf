-- Config struct is exposed as `config`.
person = Person.new("Luz Noceda", 15) -- Call a static method from class.

person.have_rights = person:do_person_have_rights() -- Call a static method from an instance.

-- Call instance mutating methods.
person.birthday() -- Now Luz is 16 y/o.
person.birthday() -- And now 17 y/o.
