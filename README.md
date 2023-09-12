
#      Forum

  


## Description
This collaborative project, aims to create a web forum that facilitates communication between users, allows the association of categories with posts, enables liking and disliking of posts and comments, and provides a filtering mechanism. SQLite is utilized as the database to store user data, posts, comments, and more.

## Features

## Communication

Registered users can create posts and comments to interact with others.

Users have the option to associate one or more categories with their posts.

All posts and comments are visible to both registered and non-registered users.
## Authentication

Users can register as new forum members by providing their credentials.

A login session is created for users to access the forum, create posts, and add comments.

Cookies are employed to ensure that each user has only one active session, with an optional expiration date.

User Registration Instructions

Users must provide an email address.

Email addresses must be unique to prevent duplicate entries, resulting in an error response.

Users are required to provide a username.

Users must specify a password.

Passwords are securely encrypted and stored.

## Likes and Dislikes

Registered users can like or dislike posts and comments.

The number of likes and dislikes is visible to all users, whether registered or not.

## Filtering

Users have the ability to filter displayed posts by categories, created posts, and liked posts.

Filtering by categories can be seen as subforums, each dedicated to a specific topic.

Filtering by created and liked posts is available only to registered users.

## Database

The project leverages SQLite as the database to store user information, posts, comments, categories, likes, and dislikes. For improved performance and structural organization, consider designing an entity relationship diagram and building your database accordingly.

To interact with the database, you must use at least one SELECT, one CREATE, and one INSERT query.
## Implementation Details


## Algorithm

1. Initialize the web server to handle HTTP requests and responses.

2. Set up the SQLite database to store user data, posts, comments, categories, likes, and dislikes.

3. Create routes and handlers for various functionalities:

   - Route for user registration:
     - Accept user input for email, username, and password.
     - Check if the email is unique; if not, return an error response.
     - Encrypt the password securely (Bonus task).
     - Store user information in the database.
     - Create a login session with a unique session token and optional expiration date using cookies.

   - Route for user login:
     - Accept user input for email and password.
     - Verify if the email and password match the stored credentials in the database.
     - If authenticated, create a login session and set the user as logged in.
     - Redirect the user to the forum.

   - Route for creating posts:
     - Only accessible to logged-in users.
     - Accept user input for post content and optional categories.
     - Store the post in the database, associating it with the user and selected categories.

   - Route for creating comments:
     - Only accessible to logged-in users.
     - Accept user input for comment content and the post it belongs to.
     - Store the comment in the database, associating it with the user and the post.

   - Route for liking and disliking posts and comments:
     - Only accessible to logged-in users.
     - Allow users to like or dislike posts and comments.
     - Update the likes and dislikes count for the respective posts or comments in the database.

   - Route for filtering posts:
     - Allow users to filter posts by categories, created posts, and liked posts.
     - Display filtered posts to the user based on their selection.

4. Implement Docker to containerize the project for easy deployment and scalability.

5. Handle website errors and HTTP status codes appropriately throughout the project.

6. Implement coding best practices for clean and maintainable code.

7. Optionally, include unit test files for testing various functionalities.

8. Deploy the Dockerized project on a web server, making it accessible to users.

## Usage

- To use the server, the user must :

- Clone the project :
```
  git clone https://learn.zone01dakar.sn/git/frdiouf/forum
```
- Go to the project directory :
```
  cd forum
```
- Start the server :
```
  go run .
```
# Using with Docker

- Try to run the command :
```
 docker image build [OPTINS] PATH | URL | -
```
  - To build the image using using the project Dockerfiles and run the command :
  
   ```docker images``` to see images.

- Try running the command :
```
docker container run [OPTIONS] IMAGE [COMMAND] [ARG...] 
```
- To start the containers using the images just created and run the command :

 ```docker ps -a``` to see containers.

- Click on the link: http://localhost:8080/ or go directly to a browser and type localhost:8080

From there, he will be able to write the text and select a banner. Then click on the "Test" button to have the Ascii graphic representation of the tex

## Authors

- [@frdiouf](https://learn.zone01dakar.sn/git/frdiouf)
- [@mamoundiaye](https://learn.zone01dakar.sn/git/mamoundiaye)
- [@abdouladieng](https://learn.zone01dakar.sn/git/abdouladieng)
- [@alogou](https://learn.zone01dakar.sn/git/alogou)
- [@sdakodo](https://learn.zone01dakar.sn/git/sdakodo)
