FROM ruby:3.3-alpine
WORKDIR /app
RUN apk add --no-cache build-base
COPY Gemfile .
RUN bundle install --quiet
COPY app.rb .
EXPOSE 8080
CMD ["ruby", "app.rb"]
